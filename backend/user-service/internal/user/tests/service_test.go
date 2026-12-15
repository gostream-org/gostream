package user_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/gostream-org/gostream/user-service/internal/testutil"
	"github.com/gostream-org/gostream/user-service/internal/user"
)

func TestRegisterLoginAndLogout(t *testing.T) {
	repo := testutil.NewMemoryRepository()
	s := user.NewService(repo, time.Hour)
	ctx := context.Background()
	u, session, err := s.Register(ctx, user.RegisterRequest{DisplayName: "  Alex  ", Email: " ALEX@example.com ", Password: "valid-password"})
	if err != nil {
		t.Fatal(err)
	}
	if u.Email != "alex@example.com" || u.DisplayName != "Alex" {
		t.Fatalf("not normalized: %+v", u)
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte("valid-password")) != nil {
		t.Fatal("password was not hashed")
	}
	if len(session.Token) != 64 || repo.Sessions[string(user.TokenHash(session.Token))].User.ID != u.ID {
		t.Fatal("session hash not stored")
	}
	if _, ok := repo.Sessions[session.Token]; ok {
		t.Fatal("raw session token stored")
	}
	if _, _, err = s.Register(ctx, user.RegisterRequest{DisplayName: "Other", Email: u.Email, Password: "other-password"}); !errors.Is(err, user.ErrEmailTaken) {
		t.Fatalf("duplicate: %v", err)
	}
	for _, in := range []user.LoginRequest{{Email: u.Email, Password: "wrong-password"}, {Email: "missing@example.com", Password: "valid-password"}} {
		if _, _, err = s.Login(ctx, in); !errors.Is(err, user.ErrCredentials) {
			t.Fatalf("credentials leaked: %v", err)
		}
	}
	_, second, err := s.Login(ctx, user.LoginRequest{Email: " ALEX@example.com ", Password: "valid-password"})
	if err != nil {
		t.Fatal(err)
	}
	if second.Token == session.Token {
		t.Fatal("session token reused")
	}
	if _, err = s.Authenticate(ctx, second.Token); err != nil {
		t.Fatal(err)
	}
	if err = s.Logout(ctx, second.Token); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Authenticate(ctx, second.Token); !errors.Is(err, user.ErrUnauthorized) {
		t.Fatal("revoked session still accepted")
	}
}
func TestRegistrationValidation(t *testing.T) {
	repo := testutil.NewMemoryRepository()
	s := user.NewService(repo, time.Hour)
	for _, in := range []user.RegisterRequest{
		{DisplayName: " ", Email: "bad", Password: "short"},
		{DisplayName: strings.Repeat("a", 81), Email: "Alex <alex@example.com>", Password: strings.Repeat("a", 73)},
		{DisplayName: "Alex", Email: "a@example.com", Password: strings.Repeat("é", 37)},
	} {
		_, _, err := s.Register(context.Background(), in)
		var validation *user.ValidationError
		if !errors.As(err, &validation) {
			t.Fatalf("expected validation: %v", err)
		}
	}
	if len(repo.Users) != 0 || len(repo.Sessions) != 0 {
		t.Fatal("invalid registration persisted")
	}
}
func TestSessionExpiryAndMalformedTokens(t *testing.T) {
	s := user.NewService(testutil.NewMemoryRepository(), -time.Second)
	ctx := context.Background()
	_, session, err := s.Register(ctx, user.RegisterRequest{DisplayName: "Alex", Email: "alex@example.com", Password: "valid-password"})
	if err != nil {
		t.Fatal(err)
	}
	for _, token := range []string{"", "abc", strings.Repeat("z", 64), session.Token} {
		if _, err = s.Authenticate(ctx, token); !errors.Is(err, user.ErrUnauthorized) {
			t.Fatalf("accepted invalid/expired token: %v", err)
		}
	}
}
