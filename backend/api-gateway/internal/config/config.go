package config

import (
	"encoding/hex"
	"errors"
	"net"
	"os"
	"strconv"
	"strings"

	"github.com/gostream-org/gostream/api-gateway/internal/auth"
)

type Config struct {
	Port          string
	DatabaseURL   string
	OIDC          auth.Config
	SessionKey    []byte
	Users, CAFile string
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
	c.Users = os.Getenv("USER_SERVICE_GRPC_ADDR")
	host, port, err := net.SplitHostPort(c.Users)
	n, portErr := strconv.ParseUint(port, 10, 16)
	if err != nil || host == "" || strings.ContainsAny(host, "/?#@ \t\r\n") || portErr != nil || n == 0 {
		return Config{}, errors.New("invalid USER_SERVICE_GRPC_ADDR")
	}
	enabled, err := strconv.ParseBool(os.Getenv("GRPC_TLS_ENABLED"))
	if err != nil {
		return Config{}, errors.New("invalid GRPC_TLS_ENABLED")
	}
	if enabled {
		c.CAFile = os.Getenv("GRPC_TLS_CA_FILE")
		if c.CAFile == "" {
			return Config{}, errors.New("GRPC_TLS_CA_FILE is required")
		}
	}
	return c, nil
}
