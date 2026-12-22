package auth

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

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
		status             int
	}{
		{"valid", "", "", 200},
		{"id token", "typ", "ID", 401},
		{"wrong recipient", "aud", "video-service", 401},
		{"wrong issuer", "iss", "https://other.example", 401},
		{"other client", "azp", "other", 401},
		{"missing subject", "sub", "", 401},
		{"expired", "exp", "", 401},
		{"missing bearer", "missing", "", 401},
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
			req := httptest.NewRequest("GET", "/api/v1/users/me", nil)
			if tc.field != "missing" {
				req.Header.Set("Authorization", "Bearer "+token)
			}
			req.Header.Set("Cookie", "gostream_session=irrelevant")
			w := httptest.NewRecorder()
			v.RequireBearer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if Current(r.Context()).Subject != "42" {
					t.Fatal("wrong profile")
				}
				w.WriteHeader(200)
			})).ServeHTTP(w, req)
			if w.Code != tc.status {
				t.Fatalf("status %d", w.Code)
			}
		})
	}
}
