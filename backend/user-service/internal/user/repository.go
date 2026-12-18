package user

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	q "github.com/gostream-org/gostream/user-service/internal/database/sqlc"
)

type Repository interface {
	CreateAccount(context.Context, User, []byte, time.Time) (User, error)
	ByEmail(context.Context, string) (User, error)
	CreateSession(context.Context, int64, []byte, time.Time) error
	BySession(context.Context, []byte) (User, error)
	DeleteSession(context.Context, []byte) error
}

type PostgresRepository struct {
	pool    *pgxpool.Pool
	queries *q.Queries
}

func NewRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool, q.New(pool)}
}
func model(u q.User) User {
	return User{u.ID, u.DisplayName, u.Email, u.CreatedAt.Time, u.PasswordHash}
}
func (r *PostgresRepository) CreateAccount(ctx context.Context, u User, hash []byte, expires time.Time) (User, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return User{}, err
	}
	defer tx.Rollback(ctx)
	queries := r.queries.WithTx(tx)
	record, err := queries.CreateUser(ctx, q.CreateUserParams{DisplayName: u.DisplayName, Email: u.Email, PasswordHash: u.PasswordHash})
	if err != nil {
		var pgerr *pgconn.PgError
		if errors.As(err, &pgerr) && pgerr.Code == "23505" {
			return User{}, ErrEmailTaken
		}
		return User{}, err
	}
	if err = queries.CreateSession(ctx, q.CreateSessionParams{TokenHash: hash, UserID: record.ID, ExpiresAt: pgtype.Timestamptz{Time: expires, Valid: true}}); err != nil {
		return User{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return User{}, err
	}
	return model(record), nil
}
func (r *PostgresRepository) ByEmail(ctx context.Context, email string) (User, error) {
	u, err := r.queries.UserByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrCredentials
	}
	return model(u), err
}
func (r *PostgresRepository) CreateSession(ctx context.Context, id int64, hash []byte, expires time.Time) error {
	if err := r.queries.DeleteExpiredSessions(ctx); err != nil {
		return err
	}
	return r.queries.CreateSession(ctx, q.CreateSessionParams{TokenHash: hash, UserID: id, ExpiresAt: pgtype.Timestamptz{Time: expires, Valid: true}})
}
func (r *PostgresRepository) BySession(ctx context.Context, hash []byte) (User, error) {
	u, err := r.queries.UserBySession(ctx, hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrUnauthorized
	}
	return model(u), err
}
func (r *PostgresRepository) DeleteSession(ctx context.Context, hash []byte) error {
	return r.queries.DeleteSession(ctx, hash)
}
