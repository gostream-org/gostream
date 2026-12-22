package server

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	userv1 "github.com/gostream-org/gostream/contracts/gen/user/v1"
	"github.com/gostream-org/gostream/user-service/internal/auth"
	"github.com/gostream-org/gostream/user-service/internal/config"
	"github.com/gostream-org/gostream/user-service/internal/database"
	"github.com/gostream-org/gostream/user-service/internal/database/sqlc"
	"github.com/gostream-org/gostream/user-service/internal/user"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

// Model the two sqlc operations for the RPC test without a running database.
type profiles struct {
	sqlc.DBTX
	name    string
	creates int
	err     error
}

func (p *profiles) QueryRow(_ context.Context, _ string, _ ...any) pgx.Row { return p }
func (p *profiles) Scan(dst ...any) error {
	if p.err != nil {
		return p.err
	}
	if p.name == "" {
		return pgx.ErrNoRows
	}
	*dst[0].(*string) = "be329b0c-39d5-47cb-bcd2-44d26ef02235"
	*dst[1].(*string) = p.name
	*dst[2].(*int64) = 42
	return nil
}
func (p *profiles) Exec(_ context.Context, _ string, args ...any) (pgconn.CommandTag, error) {
	p.name = args[2].(string)
	p.creates++
	return pgconn.CommandTag{}, nil
}

func profileClient(t *testing.T, db sqlc.DBTX, name string) (userv1.UserServiceClient, context.Context) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &key.PublicKey, Use: "sig", Algorithm: "RS256"}}})
	}))
	t.Cleanup(jwks.Close)
	const issuer = "https://accounts.example/realms/gostream"
	verifier, err := auth.New(issuer, strings.Replace(jwks.URL, "127.0.0.1", "localhost", 1), "gateway")
	if err != nil {
		t.Fatal(err)
	}
	srv, err := NewGRPC(config.Config{}, verifier, user.NewServer(sqlc.New(db)))
	if err != nil {
		t.Fatal(err)
	}
	listener := bufconn.Listen(1024 * 1024)
	go srv.Serve(listener)
	t.Cleanup(srv.Stop)
	conn, err := grpc.NewClient("passthrough:///test", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: key}, nil)
	if err != nil {
		t.Fatal(err)
	}
	token, err := jwt.Signed(signer).Claims(map[string]any{"iss": issuer, "typ": "Bearer", "azp": "gateway", "aud": "user-service", "sub": "rpc-test", "name": name, "email": "anna@example.org", "exp": time.Now().Add(time.Minute).Unix()}).Serialize()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	t.Cleanup(cancel)
	return userv1.NewUserServiceClient(conn), metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token)
}

func TestProfileRPC(t *testing.T) {
	db := &profiles{}
	client, ctx := profileClient(t, db, "  ")
	_, err := client.GetMe(metadata.NewOutgoingContext(ctx, metadata.MD{}), &userv1.GetMeRequest{})
	if status.Code(err) != codes.Unauthenticated {
		t.Fatal(err)
	}
	for range 2 {
		profile, err := client.GetMe(ctx, &userv1.GetMeRequest{})
		if err != nil || profile.PublicId != "be329b0c-39d5-47cb-bcd2-44d26ef02235" || profile.DisplayName != "GoStream user" || db.creates != 1 {
			t.Fatal(profile, err)
		}
	}
	for err, want := range map[error]codes.Code{&pgconn.PgError{Code: "08006"}: codes.Unavailable, errors.New("private details"): codes.Internal} {
		db.err = err
		_, got := client.GetMe(ctx, &userv1.GetMeRequest{})
		if status.Code(got) != want {
			t.Fatal(got)
		}
	}
}

func TestProfilePostgres(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("requires disposable profile database")
	}
	pool, err := database.Open(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	tx, err := pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(t.Context())
	client, ctx := profileClient(t, tx, " Anna ")
	first, err := client.GetMe(ctx, &userv1.GetMeRequest{})
	if err != nil || first.DisplayName != "Anna" {
		t.Fatal(first, err)
	}
	_, err = tx.Exec(ctx, `WITH other AS (
		INSERT INTO profiles (issuer, subject, display_name) VALUES ('other', 'other', 'Other') RETURNING id
	) INSERT INTO uploads (profile_id, title) SELECT id, 'Private' FROM other UNION ALL SELECT id, 'Weekend' FROM profiles WHERE public_id = $1`, first.PublicId)
	if err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []string{" ", "bad\nname", strings.Repeat("a", 61)} {
		if _, err := client.UpdateDisplayName(ctx, &userv1.UpdateDisplayNameRequest{DisplayName: invalid}); status.Code(err) != codes.InvalidArgument {
			t.Fatal("invalid name accepted", err)
		}
	}
	updated, err := client.UpdateDisplayName(ctx, &userv1.UpdateDisplayNameRequest{DisplayName: "  Ania  "})
	if err != nil || updated.DisplayName != "Ania" {
		t.Fatal(updated, err)
	}
	var other string
	if err := tx.QueryRow(ctx, "SELECT display_name FROM profiles WHERE issuer='other'").Scan(&other); err != nil || other != "Other" {
		t.Fatal(other, err)
	}
	second, err := client.GetMe(ctx, &userv1.GetMeRequest{IncludeUploads: true})
	if err != nil || first.PublicId == "" || second.PublicId != first.PublicId || second.DisplayName != "Ania" || second.Email != "anna@example.org" || len(second.Uploads) != 1 || second.Uploads[0].Title != "Weekend" {
		t.Fatal(second, err)
	}
}

func TestServerLifecycle(t *testing.T) {
	cfg := config.Config{HTTPPort: "0", GRPCHost: "127.0.0.1", GRPCPort: "0"}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := Run(ctx, cfg, http.NotFoundHandler(), grpc.NewServer()); err != nil {
		t.Fatal(err)
	}
	cfg.HTTPPort = "invalid"
	if err := Run(t.Context(), cfg, http.NotFoundHandler(), grpc.NewServer()); err == nil {
		t.Fatal("expected listener failure")
	}
}
