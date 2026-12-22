package config

import "testing"

func TestLoad(t *testing.T) {
	t.Setenv("GRPC_TLS_ENABLED", "false")
	t.Setenv("GRPC_PORT", "")
	t.Setenv("HTTP_PORT", "")
	t.Setenv("DATABASE_URL", "")
	if _, err := Load(); err == nil {
		t.Fatal("missing database accepted")
	}
	t.Setenv("DATABASE_URL", "postgres://db/users")
	cfg, err := Load()
	if err != nil || cfg.HTTPPort != "8080" {
		t.Fatalf("default port: %q, %v", cfg.HTTPPort, err)
	}
	for _, port := range []string{"0", "65536", "abc"} {
		t.Setenv("HTTP_PORT", port)
		if _, err := Load(); err == nil {
			t.Errorf("accepted port %s", port)
		}
	}
}

func TestGRPCConfig(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://db/users")
	t.Setenv("HTTP_PORT", "8080")
	t.Setenv("GRPC_TLS_ENABLED", "false")
	for _, port := range []string{"0", "65536", "xyz", "8080", "08080"} {
		t.Setenv("GRPC_PORT", port)
		if _, err := Load(); err == nil {
			t.Errorf("accepted %q", port)
		}
	}
	t.Setenv("GRPC_PORT", "50051")
	t.Setenv("GRPC_TLS_KEY_FILE", "")
	for _, mode := range []string{"", "bogus", "true"} {
		t.Setenv("GRPC_TLS_ENABLED", mode)
		if _, err := Load(); err == nil {
			t.Errorf("accepted mode %q without key", mode)
		}
	}
}
