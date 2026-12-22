package auth

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/gostream-org/gostream/user-service/internal/httpapi"
)

type Identity struct {
	Subject string `json:"sub"`
	Issuer  string `json:"iss"`
	Name    string `json:"name"`
	Type    string `json:"typ"`
	Client  string `json:"azp"`
}

type Verifier struct {
	jwt    *oidc.IDTokenVerifier
	client string
}

func New(issuer, jwks, client string) (*Verifier, error) {
	for _, raw := range []string{issuer, jwks} {
		u, err := url.Parse(raw)
		if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "keycloak"))) {
			return nil, errors.New("invalid Keycloak issuer or JWKS URL")
		}
	}
	if client == "" {
		return nil, errors.New("missing OIDC_CLIENT_ID")
	}
	ctx := oidc.ClientContext(context.Background(), &http.Client{Timeout: 5 * time.Second})
	keys := oidc.NewRemoteKeySet(ctx, jwks)
	return &Verifier{oidc.NewVerifier(issuer, keys, &oidc.Config{ClientID: "user-service", SupportedSigningAlgs: []string{oidc.RS256}}), client}, nil
}

type identityKey struct{}

func (v *Verifier) RequireBearer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		id, err := v.verify(r)
		if err != nil {
			w.Header().Set("WWW-Authenticate", "Bearer")
			httpapi.Error(w, 401)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), identityKey{}, id)))
	})
}

func (v *Verifier) verify(r *http.Request) (Identity, error) {
	header := strings.Fields(r.Header.Get("Authorization"))
	if len(r.Header.Values("Authorization")) != 1 || len(header) != 2 || !strings.EqualFold(header[0], "Bearer") {
		return Identity{}, errors.New("missing bearer token")
	}
	token, err := v.jwt.Verify(r.Context(), header[1])
	if err != nil {
		return Identity{}, err
	}
	var id Identity
	if token.Claims(&id) != nil || id.Type != "Bearer" || id.Client != v.client || strings.TrimSpace(id.Subject) == "" {
		return Identity{}, errors.New("invalid access token claims")
	}
	return id, nil
}

func Current(ctx context.Context) Identity {
	return ctx.Value(identityKey{}).(Identity)
}
