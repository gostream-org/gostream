package auth

import (
	"bytes"
	"context"
	"errors"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gostream-org/gostream/api-gateway/internal/database"
	"golang.org/x/oauth2"
)

func TestSessionEncryption(t *testing.T) {
	if _, err := NewStore(nil, []byte("short")); err == nil {
		t.Fatal("short key accepted")
	}
	store, err := NewStore(nil, make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	token := &oauth2.Token{AccessToken: "access-secret", RefreshToken: "refresh-secret", Expiry: time.Now().Add(time.Hour)}
	hash := digest("first")
	data, err := store.seal(hash, token)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte(token.AccessToken)) || bytes.Contains(data, []byte(token.RefreshToken)) {
		t.Fatal("plaintext token in database")
	}
	got, err := store.open(hash, data)
	if err != nil || got.RefreshToken != token.RefreshToken {
		t.Fatal("token round trip failed")
	}
	if _, err = store.open(digest("second"), data); err == nil {
		t.Fatal("accepted credentials for another session")
	}
	data[0] ^= 1
	if _, err = store.open(hash, data); err == nil {
		t.Fatal("accepted modified credentials")
	}
}

func TestRefreshAndLogout(t *testing.T) {
	url := os.Getenv("TEST_SESSION_DATABASE_URL")
	if url == "" {
		t.Skip("requires disposable gateway database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	pool, err := database.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	s, err := NewStore(pool, make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	session := oauth2.GenerateVerifier()
	old := &oauth2.Token{AccessToken: "old", RefreshToken: "refresh", Expiry: time.Now().Add(-time.Minute)}
	if err = s.start(ctx, "", session, old); err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	refresh := func(_ context.Context, tok *oauth2.Token) (*oauth2.Token, error) {
		calls.Add(1)
		time.Sleep(40 * time.Millisecond)
		return &oauth2.Token{AccessToken: "fresh", RefreshToken: "rotated", Expiry: time.Now().Add(time.Hour)}, nil
	}
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			got, err := s.access(ctx, session, refresh)
			if err != nil || got != "fresh" {
				t.Errorf("refresh failed: %v", err)
			}
		})
	}
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatal("concurrent refreshes")
	}
	if err = s.end(ctx, session); err != nil {
		t.Fatal(err)
	}
	if _, err = s.access(ctx, session, refresh); !errors.Is(err, errUnauthorized) {
		t.Fatal("logged out session accepted")
	}
}
