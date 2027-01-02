package authjwt

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestConfiguredAudience(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keys := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &key.PublicKey, Use: "sig", Algorithm: "RS256"}}})
	}))
	defer keys.Close()
	issuer := "https://accounts.example/realms/gostream"
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: key}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, audience := range []string{"user-service", "video-service"} {
		t.Run(audience, func(t *testing.T) {
			verifier, err := New(issuer, strings.Replace(keys.URL, "127.0.0.1", "localhost", 1), "gateway", audience)
			if err != nil {
				t.Fatal(err)
			}
			for _, tokenAudience := range []string{"user-service", "video-service"} {
				token, err := jwt.Signed(signer).Claims(map[string]any{"iss": issuer, "sub": "42", "typ": "Bearer", "azp": "gateway", "aud": tokenAudience, "exp": time.Now().Add(time.Minute).Unix()}).Serialize()
				if err != nil {
					t.Fatal(err)
				}
				_, err = verifier.Verify(t.Context(), token)
				if (err == nil) != (tokenAudience == audience) {
					t.Fatalf("configured=%s token=%s err=%v", audience, tokenAudience, err)
				}
			}
		})
	}
	if _, err := New(issuer, keys.URL, "gateway", ""); err == nil {
		t.Fatal("empty audience accepted")
	}
}

func TestAccessTokens(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: key}, nil)
	if err != nil {
		t.Fatal(err)
	}
	const issuer = "https://accounts.example/realms/gostream"
	v := Verifier{oidc.NewVerifier(issuer, &oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{&key.PublicKey}}, &oidc.Config{ClientID: "user-service"}), "gostream-backend"}
	for _, tc := range []struct {
		name, field, value string
		want               codes.Code
	}{
		{"valid", "", "", codes.OK},
		{"id token", "typ", "ID", codes.Unauthenticated},
		{"wrong recipient", "aud", "video-service", codes.Unauthenticated},
		{"wrong issuer", "iss", "https://other.example", codes.Unauthenticated},
		{"other client", "azp", "other", codes.Unauthenticated},
		{"missing subject", "sub", "", codes.Unauthenticated},
		{"expired", "exp", "", codes.Unauthenticated},
		{"duplicate", "duplicate", "", codes.Unauthenticated},
		{"wrong scheme", "basic", "", codes.Unauthenticated},
		{"invalid signature", "signature", "", codes.Unauthenticated},
		{"missing bearer", "missing", "", codes.Unauthenticated},
	} {
		t.Run(tc.name, func(t *testing.T) {
			claims := map[string]any{"iss": issuer, "typ": "Bearer", "azp": v.client, "aud": "user-service", "sub": "42", "exp": time.Now().Add(time.Minute).Unix()}
			if tc.field == "exp" {
				claims["exp"] = time.Now().Add(-time.Minute).Unix()
			} else if tc.field != "" {
				claims[tc.field] = tc.value
			}
			token, err := jwt.Signed(signer).Claims(claims).Serialize()
			if err != nil {
				t.Fatal(err)
			}
			md := metadata.Pairs("authorization", "Bearer "+token)
			switch tc.field {
			case "missing":
				md = nil
			case "duplicate":
				md.Append("authorization", "Bearer "+token)
			case "basic":
				md.Set("authorization", "Basic "+token)
			case "signature":
				md.Set("authorization", "Bearer "+token+"AA")
			}
			called := false
			_, err = v.UnaryInterceptor()(metadata.NewIncomingContext(context.Background(), md), nil, nil, func(ctx context.Context, _ any) (any, error) {
				called = true
				if Current(ctx).Subject != "42" || Current(ctx).Issuer != issuer {
					t.Fatal("wrong identity")
				}
				return nil, nil
			})
			if status.Code(err) != tc.want || called != (tc.want == codes.OK) {
				t.Fatalf("called=%v, error=%v", called, err)
			}
		})
	}
}
