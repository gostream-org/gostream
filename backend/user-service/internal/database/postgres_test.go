package database

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/gostream-org/gostream/user-service/internal/database/sqlc"
)

func TestMigrationsAndProfile(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("requires disposable TEST_DATABASE_URL")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	{
		pool, err := Open(ctx, url)
		if err != nil {
			t.Fatal(err)
		}
		pool.Close()
	}
	pool, err := Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, "INSERT INTO profiles (issuer, subject, display_name) VALUES ('test', '42', 'Alice')")
	if err != nil {
		t.Fatal(err)
	}
	profile, err := sqlc.New(tx).GetProfileByIdentity(ctx, sqlc.GetProfileByIdentityParams{Issuer: "test", Subject: "42"})
	if err != nil || profile.DisplayName != "Alice" {
		t.Fatalf("profile lookup: %v, %v", profile, err)
	}
}
