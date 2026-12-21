package config

import "testing"

func TestLoad(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("DATABASE_URL", "")
	if _, err := Load(); err == nil {
		t.Fatal("missing database accepted")
	}
	t.Setenv("DATABASE_URL", "postgres://db/users")
	cfg, err := Load()
	if err != nil || cfg.Port != "8080" {
		t.Fatalf("default port: %q, %v", cfg.Port, err)
	}
	for _, port := range []string{"0", "65536", "abc"} {
		t.Setenv("PORT", port)
		if _, err := Load(); err == nil {
			t.Errorf("accepted port %s", port)
		}
	}
}

func TestOIDCConfig(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://db/users")
	t.Setenv("PORT", "8080")
	t.Setenv("OIDC_ISSUER", "http://localhost:8180/realms/gostream")
	t.Setenv("OIDC_CLIENT_ID", "gostream-backend")
	t.Setenv("OIDC_REDIRECT_URL", "http://localhost:3000/api/auth/callback")
	t.Setenv("OIDC_DIAL_ADDR", "keycloak:8080")
	t.Setenv("OIDC_CLIENT_SECRET", "")
	if _, err := Load(); err == nil {
		t.Fatal("accepted missing OIDC secret")
	}
	t.Setenv("OIDC_CLIENT_SECRET", "test")
	if cfg, err := Load(); err != nil || cfg.OIDC == nil {
		t.Fatalf("valid OIDC config rejected: %v", err)
	}
	t.Setenv("OIDC_ISSUER", "http://example.org")
	if _, err := Load(); err == nil {
		t.Fatal("accepted remote issuer over plain HTTP")
	}
}
