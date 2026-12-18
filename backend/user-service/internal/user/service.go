package user

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repo      Repository
	ttl       time.Duration
	dummyHash []byte
}

func NewService(repo Repository, ttl time.Duration) *Service {
	hash, err := bcrypt.GenerateFromPassword([]byte("dummy-password-never-used"), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}
	return &Service{repo, ttl, hash}
}
func Email(value string) string { return strings.ToLower(strings.TrimSpace(value)) }
func validEmail(value string) bool {
	a, err := mail.ParseAddress(value)
	return err == nil && a.Address == value && len(value) <= 254 && strings.Contains(value, "@")
}
func newSession(ttl time.Duration) (Session, error) {
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return Session{}, err
	}
	return Session{hex.EncodeToString(raw[:]), time.Now().UTC().Add(ttl)}, nil
}
func TokenHash(token string) []byte { hash := sha256.Sum256([]byte(token)); return hash[:] }
func (s *Service) Register(ctx context.Context, in RegisterRequest) (User, Session, error) {
	in.Email = Email(in.Email)
	in.DisplayName = strings.TrimSpace(in.DisplayName)
	fields := map[string]string{}
	if n := utf8.RuneCountInString(in.DisplayName); n < 1 || n > 80 {
		fields["displayName"] = "Use a display name between 1 and 80 characters."
	}
	if !validEmail(in.Email) {
		fields["email"] = "Please enter a valid email address."
	}
	if utf8.RuneCountInString(in.Password) < 8 || len(in.Password) > 72 {
		fields["password"] = "Use at least 8 characters and at most 72 bytes."
	}
	if len(fields) > 0 {
		return User{}, Session{}, &ValidationError{fields}
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, Session{}, err
	}
	session, err := newSession(s.ttl)
	if err != nil {
		return User{}, Session{}, err
	}
	u, err := s.repo.CreateAccount(ctx, User{DisplayName: in.DisplayName, Email: in.Email, PasswordHash: string(hash)}, TokenHash(session.Token), session.ExpiresAt)
	return u, session, err
}
func (s *Service) Login(ctx context.Context, in LoginRequest) (User, Session, error) {
	u, err := s.repo.ByEmail(ctx, Email(in.Email))
	if err != nil && !errors.Is(err, ErrCredentials) {
		return User{}, Session{}, err
	}
	hash := []byte(u.PasswordHash)
	if err != nil {
		hash = s.dummyHash
	}
	compareErr := bcrypt.CompareHashAndPassword(hash, []byte(in.Password))
	if err != nil || compareErr != nil || len(in.Password) > 72 {
		return User{}, Session{}, ErrCredentials
	}
	session, err := newSession(s.ttl)
	if err != nil {
		return User{}, Session{}, err
	}
	if err = s.repo.CreateSession(ctx, u.ID, TokenHash(session.Token), session.ExpiresAt); err != nil {
		return User{}, Session{}, err
	}
	return u, session, nil
}
func (s *Service) Authenticate(ctx context.Context, token string) (User, error) {
	if len(token) != 64 {
		return User{}, ErrUnauthorized
	}
	if _, err := hex.DecodeString(token); err != nil {
		return User{}, ErrUnauthorized
	}
	return s.repo.BySession(ctx, TokenHash(token))
}
func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return s.repo.DeleteSession(ctx, TokenHash(token))
}
