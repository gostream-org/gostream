package config_test

import (
	"testing"
	"time"

	"github.com/gostream-org/gostream/user-service/internal/config"
)

func environment(t *testing.T) {
	t.Helper()
	for _, key := range []string{"PORT", "DATABASE_URL", "COOKIE_SECURE", "TRUST_PROXY", "APP_ORIGINS"} {
		t.Setenv(key, "")
	}
	t.Setenv("DATABASE_URL", "postgres://localhost/test")
}

func TestDevelopmentDefaults(t *testing.T) {
	environment(t)
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != "8080" || cfg.SecureCookies || cfg.TrustProxy || cfg.SessionTTL != 7*24*time.Hour || len(cfg.Origins) != 2 {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}
func TestInvalidConfiguration(t *testing.T) {
	for _, pair := range [][2]string{{"PORT", "abc"}, {"PORT", "0"}, {"DATABASE_URL", ""}, {"COOKIE_SECURE", "perhaps"}, {"TRUST_PROXY", "perhaps"}, {"APP_ORIGINS", "*"}, {"APP_ORIGINS", "https://example.com/path"}, {"APP_ORIGINS", "https://example.com,"}} {
		t.Run(pair[0]+"="+pair[1], func(t *testing.T) {
			environment(t)
			t.Setenv(pair[0], pair[1])
			if _, err := config.Load(); err == nil {
				t.Fatal("invalid setting accepted")
			}
		})
	}
}
func TestProductionConfiguration(t *testing.T) {
	environment(t)
	t.Setenv("COOKIE_SECURE", "true")
	t.Setenv("TRUST_PROXY", "true")
	t.Setenv("APP_ORIGINS", "https://gostream.example.com")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.SecureCookies || !cfg.TrustProxy || cfg.Origins[0] != "https://gostream.example.com" {
		t.Fatal("production flags ignored")
	}
}
