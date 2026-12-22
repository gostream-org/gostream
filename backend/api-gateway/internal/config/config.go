package config

import (
	"encoding/hex"
	"errors"
	"net/url"
	"os"
	"strconv"

	"github.com/gostream-org/gostream/api-gateway/internal/auth"
)

type Config struct {
	Port        string
	DatabaseURL string
	OIDC        auth.Config
	SessionKey  []byte
	Users       *url.URL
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
	if err := oidc.Validate(); err != nil {
		return Config{}, err
	}
	c.OIDC = oidc
	key, err := hex.DecodeString(os.Getenv("SESSION_KEY"))
	if err != nil || len(key) != 32 {
		return Config{}, errors.New("SESSION_KEY must be 64 hex characters")
	}
	c.SessionKey = key
	users, err := url.Parse(os.Getenv("USER_SERVICE_URL"))
	if err != nil || users.Hostname() == "" || (users.Scheme != "http" && users.Scheme != "https") || users.User != nil || users.Path != "" || users.RawQuery != "" || users.Fragment != "" {
		return Config{}, errors.New("invalid USER_SERVICE_URL")
	}
	c.Users = users
	return c, nil
}
