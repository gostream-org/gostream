package config

import (
	"errors"
	"os"
	"strconv"

	"github.com/gostream-org/gostream/user-service/internal/auth"
)

type Config struct {
	Port        string
	DatabaseURL string
	OIDC        *auth.Config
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
	oidc := auth.Config{
		Issuer: os.Getenv("OIDC_ISSUER"), ClientID: os.Getenv("OIDC_CLIENT_ID"),
		ClientSecret: os.Getenv("OIDC_CLIENT_SECRET"), RedirectURL: os.Getenv("OIDC_REDIRECT_URL"),
		DialAddr: os.Getenv("OIDC_DIAL_ADDR"),
	}
	if oidc != (auth.Config{}) {
		if err := oidc.Validate(); err != nil {
			return Config{}, err
		}
		c.OIDC = &oidc
	}
	return c, nil
}
