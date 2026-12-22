package auth

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/oauth2"
)

var errUnauthorized = errors.New("invalid or expired session")

type Store struct {
	pool   *pgxpool.Pool
	cipher cipher.AEAD
}

func NewStore(pool *pgxpool.Pool, key []byte) (*Store, error) {
	if len(key) != 32 {
		return nil, errors.New("SESSION_KEY must contain 32 bytes")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, err
	}
	return &Store{pool, aead}, nil
}

// Bind each encrypted token pair to its session hash.
func (s *Store) seal(hash []byte, t *oauth2.Token) ([]byte, error) {
	data, err := json.Marshal(t)
	if err != nil {
		return nil, err
	}
	return s.cipher.Seal(nil, nil, data, hash), nil
}

func (s *Store) open(hash, data []byte) (*oauth2.Token, error) {
	raw, err := s.cipher.Open(nil, nil, data, hash)
	if err != nil {
		return nil, errUnauthorized
	}
	var t oauth2.Token
	if json.Unmarshal(raw, &t) != nil || t.AccessToken == "" || t.Expiry.IsZero() {
		return nil, errUnauthorized
	}
	return &t, nil
}

func (s *Store) start(ctx context.Context, old, session string, t *oauth2.Token) error {
	hash := digest(session)
	data, err := s.seal(hash, t)
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "DELETE FROM gateway_sessions WHERE expires_at <= now() OR token_hash=$1", digest(old)); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, "INSERT INTO gateway_sessions(token_hash,credentials) VALUES ($1,$2)", hash, data)
		return err
	})
}

func (s *Store) end(ctx context.Context, session string) error {
	_, err := s.pool.Exec(ctx, "DELETE FROM gateway_sessions WHERE token_hash=$1", digest(session))
	return err
}

type refreshFunc func(context.Context, *oauth2.Token) (*oauth2.Token, error)

func (s *Store) access(ctx context.Context, session string, refresh refreshFunc) (string, error) {
	hash := digest(session)
	var access string
	// Serialize refreshes for one session, including across gateway replicas.
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var data []byte
		err := tx.QueryRow(ctx, "SELECT credentials FROM gateway_sessions WHERE token_hash=$1 AND expires_at > now() FOR UPDATE", hash).Scan(&data)
		if errors.Is(err, pgx.ErrNoRows) {
			return errUnauthorized
		}
		if err != nil {
			return err
		}
		t, err := s.open(hash, data)
		if err != nil {
			return err
		}
		if !t.Valid() {
			if t.RefreshToken == "" {
				return errUnauthorized
			}
			t, err = refresh(ctx, t)
			if err != nil {
				var failure *oauth2.RetrieveError
				if errors.As(err, &failure) && failure.ErrorCode == "invalid_grant" {
					return errUnauthorized
				}
				return err
			}
			if !t.Valid() || t.Expiry.IsZero() {
				return errUnauthorized
			}
			data, err = s.seal(hash, t)
			if err != nil {
				return err
			}
			if _, err = tx.Exec(ctx, "UPDATE gateway_sessions SET credentials=$1 WHERE token_hash=$2", data, hash); err != nil {
				return err
			}
		}
		access = t.AccessToken
		return nil
	})
	if errors.Is(err, errUnauthorized) {
		if err := s.end(ctx, session); err != nil {
			return "", err
		}
	}
	return access, err
}
