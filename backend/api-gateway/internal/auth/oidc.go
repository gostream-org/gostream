package auth

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

type Config struct {
	Issuer, ClientID, ClientSecret, RedirectURL, DialAddr string
}

type Client struct {
	oauth    oauth2.Config
	verifier *oidc.IDTokenVerifier
	http     *http.Client
}

type Identity struct {
	Issuer  string   `json:"iss"`
	Subject string   `json:"sub"`
	Name    string   `json:"name"`
	Roles   []string `json:"roles"`
}

func validURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Hostname() != "" && u.User == nil && u.RawQuery == "" && u.Fragment == "" &&
		(u.Scheme == "https" || (u.Scheme == "http" && u.Hostname() == "localhost"))
}

func (cfg Config) Validate() error {
	if !validURL(cfg.Issuer) || !validURL(cfg.RedirectURL) || cfg.ClientID == "" || cfg.ClientSecret == "" {
		return errors.New("invalid or incomplete OIDC configuration")
	}
	if cfg.DialAddr != "" {
		if _, _, err := net.SplitHostPort(cfg.DialAddr); err != nil {
			return errors.New("invalid OIDC_DIAL_ADDR")
		}
	}
	return nil
}

func New(ctx context.Context, cfg Config) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	client := &http.Client{Timeout: 8 * time.Second}
	if cfg.DialAddr != "" {
		// Docker uses a different network address for the same public issuer.
		issuer, _ := url.Parse(cfg.Issuer)
		transport := http.DefaultTransport.(*http.Transport).Clone()
		transport.Proxy = nil
		dial := transport.DialContext
		transport.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
			if addr == issuer.Host {
				addr = cfg.DialAddr
			}
			return dial(ctx, network, addr)
		}
		client.Transport = transport
	}
	provider, err := oidc.NewProvider(oidc.ClientContext(ctx, client), cfg.Issuer)
	if err != nil {
		return nil, err
	}
	endpoint := provider.Endpoint()
	endpoint.AuthStyle = oauth2.AuthStyleInHeader
	return &Client{
		http:     client,
		verifier: provider.Verifier(&oidc.Config{ClientID: cfg.ClientID}),
		oauth:    oauth2.Config{ClientID: cfg.ClientID, ClientSecret: cfg.ClientSecret, RedirectURL: cfg.RedirectURL, Endpoint: endpoint, Scopes: []string{oidc.ScopeOpenID, "profile", "email"}},
	}, nil
}

// AuthorizationURL expects fresh, server-generated values bound to one browser session.
func (c *Client) AuthorizationURL(state, nonce, verifier string) string {
	return c.oauth.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier))
}

// Exchange must only be called after checking state and consuming the login session.
func (c *Client) Exchange(ctx context.Context, code, nonce, verifier string) (Identity, *oauth2.Token, error) {
	if code == "" || nonce == "" || verifier == "" {
		return Identity{}, nil, errors.New("missing login parameters")
	}
	token, err := c.oauth.Exchange(oidc.ClientContext(ctx, c.http), code, oauth2.VerifierOption(verifier))
	if err != nil {
		return Identity{}, nil, err
	}
	raw, _ := token.Extra("id_token").(string)
	identity, err := c.verify(ctx, raw, nonce)
	if err != nil {
		return Identity{}, nil, err
	}
	return identity, token, nil
}

func (c *Client) verify(ctx context.Context, raw, nonce string) (Identity, error) {
	id, err := c.verifier.Verify(ctx, raw)
	if err != nil {
		return Identity{}, err
	}
	if nonce == "" || id.Nonce != nonce || strings.TrimSpace(id.Subject) == "" {
		return Identity{}, errors.New("invalid ID token claims")
	}
	var identity Identity
	if err := id.Claims(&identity); err != nil {
		return Identity{}, err
	}
	return identity, nil
}

func (c *Client) refresh(ctx context.Context, t *oauth2.Token) (*oauth2.Token, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	return c.oauth.TokenSource(oidc.ClientContext(ctx, c.http), t).Token()
}
