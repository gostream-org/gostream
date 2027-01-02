// Package authjwt verifies Keycloak access tokens for backend services.
package authjwt

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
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

func New(issuer, jwks, client, audience string) (*Verifier, error) {
	for _, raw := range []string{issuer, jwks} {
		u, err := url.Parse(raw)
		if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "keycloak"))) {
			return nil, errors.New("invalid Keycloak issuer or JWKS URL")
		}
	}
	if client == "" {
		return nil, errors.New("missing OIDC_CLIENT_ID")
	}
	if strings.TrimSpace(audience) == "" {
		return nil, errors.New("missing JWT audience")
	}
	ctx := oidc.ClientContext(context.Background(), &http.Client{Timeout: 5 * time.Second})
	keys := oidc.NewRemoteKeySet(ctx, jwks)
	return &Verifier{oidc.NewVerifier(issuer, keys, &oidc.Config{ClientID: audience, SupportedSigningAlgs: []string{oidc.RS256}}), client}, nil
}

type identityKey struct{}

func (v *Verifier) Verify(ctx context.Context, rawToken string) (Identity, error) {
	token, err := v.jwt.Verify(ctx, rawToken)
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
