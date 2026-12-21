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
