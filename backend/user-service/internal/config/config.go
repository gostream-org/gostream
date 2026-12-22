package config

import (
	"errors"
	"os"
	"strconv"
)

type Config struct {
	Port                   string
	DatabaseURL            string
	Issuer, JWKS, ClientID string
}

func Load() (Config, error) {
	c := Config{Port: os.Getenv("PORT"), DatabaseURL: os.Getenv("DATABASE_URL")}
	if c.Port == "" {
		c.Port = "8080"
	}
	if port, err := strconv.ParseUint(c.Port, 10, 16); err != nil || port == 0 {
		return Config{}, errors.New("invalid PORT")
	}
	if c.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	c.Issuer = os.Getenv("OIDC_ISSUER")
	c.JWKS = os.Getenv("OIDC_JWKS_URL")
	c.ClientID = os.Getenv("OIDC_CLIENT_ID")
	return c, nil
}
