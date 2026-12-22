package database

import (
	"context"
	"os"
	"regexp"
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
	q := sqlc.New(tx)
	key := sqlc.GetProfileByIdentityParams{Issuer: "test", Subject: "42"}
	profile, err := q.GetProfileByIdentity(ctx, key)
	if err != nil || profile.DisplayName != "Alice" {
		t.Fatalf("profile lookup: %v, %v", profile, err)
	}
	uuidV4 := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	if !uuidV4.MatchString(profile.PublicID) {
		t.Fatal("expected a public UUID v4")
	}
	if err := q.CreateProfile(ctx, sqlc.CreateProfileParams{Issuer: "test", Subject: "43", DisplayName: "Alice"}); err != nil {
		t.Fatal(err)
	}
	other, err := q.GetProfileByIdentity(ctx, sqlc.GetProfileByIdentityParams{Issuer: "test", Subject: "43"})
	if err != nil || other.PublicID == profile.PublicID || !uuidV4.MatchString(other.PublicID) {
		t.Fatalf("expected a distinct public UUID: %v, %v", other, err)
	}
}
