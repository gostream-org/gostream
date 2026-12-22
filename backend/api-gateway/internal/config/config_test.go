package config

import "testing"

func validConfig(t *testing.T) {
	t.Setenv("SESSION_KEY", "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef")
	t.Setenv("USER_SERVICE_GRPC_ADDR", "user-service:50051")
	t.Setenv("GRPC_TLS_ENABLED", "false")
	t.Setenv("OIDC_ISSUER", "http://localhost:8180/realms/gostream")
	t.Setenv("OIDC_CLIENT_ID", "gostream-backend")
	t.Setenv("OIDC_CLIENT_SECRET", "test")
	t.Setenv("OIDC_REDIRECT_URL", "http://localhost:3000/api/auth/callback")
}
func TestLoad(t *testing.T) {
	validConfig(t)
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
	validConfig(t)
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
	if cfg, err := Load(); err != nil || cfg.OIDC.ClientID == "" {
		t.Fatalf("valid OIDC config rejected: %v", err)
	}
	t.Setenv("OIDC_ISSUER", "http://example.org")
	if _, err := Load(); err == nil {
		t.Fatal("accepted remote issuer over plain HTTP")
	}
}

func TestGRPCConfig(t *testing.T) {
	validConfig(t)
	t.Setenv("DATABASE_URL", "postgres://db/users")
	for _, addr := range []string{"", "host", "http://host:50051", ":50051", "host:0", "host:65536", "host:xyz"} {
		t.Setenv("USER_SERVICE_GRPC_ADDR", addr)
		if _, err := Load(); err == nil {
			t.Errorf("accepted %q", addr)
		}
	}
	t.Setenv("USER_SERVICE_GRPC_ADDR", "user-rpc:50051")
	t.Setenv("GRPC_TLS_CA_FILE", "")
	for _, mode := range []string{"", "bogus", "true"} {
		t.Setenv("GRPC_TLS_ENABLED", mode)
		if _, err := Load(); err == nil {
			t.Errorf("accepted mode %q without CA", mode)
		}
	}
}
