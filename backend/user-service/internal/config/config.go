package config

import (
	"errors"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port, DatabaseURL         string
	SecureCookies, TrustProxy bool
	Origins                   []string
	SessionTTL                time.Duration
}

func Load() (Config, error) {
	c := Config{Port: os.Getenv("PORT"), DatabaseURL: os.Getenv("DATABASE_URL"), SessionTTL: 7 * 24 * time.Hour}
	if c.Port == "" {
		c.Port = "8080"
	}
	port, err := strconv.Atoi(c.Port)
	if err != nil || port < 1 || port > 65535 {
		return c, errors.New("PORT must be 1..65535")
	}
	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL is required")
	}
	for key, target := range map[string]*bool{"COOKIE_SECURE": &c.SecureCookies, "TRUST_PROXY": &c.TrustProxy} {
		if value := os.Getenv(key); value != "" {
			parsed, err := strconv.ParseBool(value)
			if err != nil {
				return c, errors.New(key + " must be a boolean")
			}
			*target = parsed
		}
	}
	origins := os.Getenv("APP_ORIGINS")
	if origins == "" {
		origins = "http://localhost:3000,http://localhost:5173"
	}
	for _, origin := range strings.Split(origins, ",") {
		origin = strings.TrimSpace(origin)
		parsed, err := url.Parse(origin)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil || parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
			return c, errors.New("APP_ORIGINS must contain exact http(s) origins without paths")
		}
		c.Origins = append(c.Origins, origin)
	}
	return c, nil
}
