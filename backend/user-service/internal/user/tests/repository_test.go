//go:build integration

package user_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/gostream-org/gostream/user-service/db"
	"github.com/gostream-org/gostream/user-service/internal/testutil"
	"github.com/gostream-org/gostream/user-service/internal/user"
)

func TestPostgresPersistenceSessionsAndMigration(t *testing.T) {
	pool := testutil.Postgres(t)
	ctx := context.Background()
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("migration not idempotent: %v", err)
	}
	repo := user.NewRepository(pool)
	service := user.NewService(repo, time.Hour)
	u, s, err := service.Register(ctx, user.RegisterRequest{DisplayName: "Alex", Email: "Alex@example.com", Password: "valid-password"})
	if err != nil {
		t.Fatal(err)
	}
	reloaded := user.NewService(user.NewRepository(pool), time.Hour)
	if got, err := reloaded.Authenticate(ctx, s.Token); err != nil || got.ID != u.ID {
		t.Fatalf("session not persistent: %v", err)
	}
	if _, _, err = reloaded.Register(ctx, user.RegisterRequest{DisplayName: "Other", Email: u.Email, Password: "other-password"}); !errors.Is(err, user.ErrEmailTaken) {
		t.Fatalf("duplicate email allowed: %v", err)
	}
	_, login, err := reloaded.Login(ctx, user.LoginRequest{Email: u.Email, Password: "valid-password"})
	if err != nil {
		t.Fatal(err)
	}
	var stored []byte
	if err = pool.QueryRow(ctx, "SELECT token_hash FROM sessions WHERE token_hash=$1", user.TokenHash(login.Token)).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if len(stored) != 32 {
		t.Fatal("raw token persisted")
	}
	if _, err = pool.Exec(ctx, "UPDATE sessions SET expires_at=now()-interval '1 second' WHERE token_hash=$1", stored); err != nil {
		t.Fatal(err)
	}
	if _, err = reloaded.Authenticate(ctx, login.Token); !errors.Is(err, user.ErrUnauthorized) {
		t.Fatal("expired session accepted")
	}
	if err = reloaded.Logout(ctx, s.Token); err != nil {
		t.Fatal(err)
	}
	if _, err = reloaded.Authenticate(ctx, s.Token); !errors.Is(err, user.ErrUnauthorized) {
		t.Fatal("logout not persisted")
	}
}
func TestAccountCreationRollsBackOnSessionFailure(t *testing.T) {
	pool := testutil.Postgres(t)
	repo := user.NewRepository(pool)
	ctx := context.Background()
	hash := user.TokenHash("collision")
	_, err := repo.CreateAccount(ctx, user.User{DisplayName: "One", Email: "one@example.com", PasswordHash: "test-hash"}, hash, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	_, err = repo.CreateAccount(ctx, user.User{DisplayName: "Two", Email: "two@example.com", PasswordHash: "test-hash"}, hash, time.Now().Add(time.Hour))
	if err == nil {
		t.Fatal("expected session collision")
	}
	if _, err = repo.ByEmail(ctx, "two@example.com"); !errors.Is(err, user.ErrCredentials) {
		t.Fatal("partial account survived rollback")
	}
}
