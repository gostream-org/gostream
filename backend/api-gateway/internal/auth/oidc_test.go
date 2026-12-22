package auth

import (
	"context"
	"html"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"regexp"
	"slices"
	"testing"

	"golang.org/x/oauth2"
)

func TestAuthorizationURL(t *testing.T) {
	c := Client{oauth: oauth2.Config{ClientID: "app", Endpoint: oauth2.Endpoint{AuthURL: "https://example.org/auth"}}}
	verifier := oauth2.GenerateVerifier()
	u, err := url.Parse(c.AuthorizationURL("state", "nonce", verifier))
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if q.Get("state") != "state" || q.Get("nonce") != "nonce" || q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") != oauth2.S256ChallengeFromVerifier(verifier) {
		t.Fatal("missing OIDC parameters")
	}
}

func TestKeycloak(t *testing.T) {
	password := os.Getenv("TEST_KEYCLOAK_PASSWORD")
	if password == "" {
		t.Skip("requires disposable Keycloak with check@example.com")
	}
	ctx := context.Background()
	cfg := Config{Issuer: "http://localhost:8180/realms/gostream", ClientID: "gostream-backend", ClientSecret: os.Getenv("GOSTREAM_CLIENT_SECRET"), RedirectURL: "http://localhost:3000/api/auth/callback", DialAddr: os.Getenv("OIDC_DIAL_ADDR")}
	c, err := New(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	jar, _ := cookiejar.New(nil)
	browser := &http.Client{Jar: jar, Transport: c.http.Transport, Timeout: c.http.Timeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	state, nonce, verifier := oauth2.GenerateVerifier(), oauth2.GenerateVerifier(), oauth2.GenerateVerifier()
	resp, err := browser.Get(c.AuthorizationURL(state, nonce, verifier))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	page, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	match := regexp.MustCompile(`<form[^>]+action="([^"]+)"`).FindSubmatch(page)
	if match == nil {
		t.Fatalf("login form missing: %d", resp.StatusCode)
	}
	action, err := url.Parse(html.UnescapeString(string(match[1])))
	if err != nil || action.Scheme != "http" || action.Host != "localhost:8180" {
		t.Fatal("unexpected login origin")
	}
	result, err := browser.PostForm(action.String(), url.Values{"username": {"check@example.com"}, "password": {password}})
	if err != nil {
		t.Fatal(err)
	}
	defer result.Body.Close()
	location, err := result.Location()
	if err != nil || location.Query().Get("state") != state || location.Host != "localhost:3000" || location.Path != "/api/auth/callback" {
		t.Fatalf("unexpected callback: %d", result.StatusCode)
	}
	identity, token, err := c.Exchange(ctx, location.Query().Get("code"), nonce, verifier)
	if err != nil {
		t.Fatal(err)
	}
	if identity.Issuer != cfg.Issuer || identity.Subject == "" || !slices.Contains(identity.Roles, "user") || slices.Contains(identity.Roles, "admin") || slices.Contains(identity.Roles, "moderator") {
		t.Fatalf("unexpected roles: %v", identity.Roles)
	}
	if _, err = c.verify(ctx, token.Extra("id_token").(string), "wrong"); err == nil {
		t.Fatal("invalid nonce accepted")
	}
}
