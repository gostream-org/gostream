package config

import (
	"errors"
	"os"
	"strconv"
)

type Config struct {
	HTTPPort, GRPCPort, GRPCHost string
	CertFile, KeyFile            string
	DatabaseURL                  string
	Issuer, JWKS, ClientID       string
}

func Load() (Config, error) {
	c := Config{HTTPPort: os.Getenv("HTTP_PORT"), GRPCPort: os.Getenv("GRPC_PORT"), GRPCHost: os.Getenv("GRPC_BIND_HOST"), DatabaseURL: os.Getenv("DATABASE_URL")}
	if c.HTTPPort == "" {
		c.HTTPPort = "8080"
	}
	if c.GRPCPort == "" {
		c.GRPCPort = "50051"
	}
	httpPort, err := strconv.ParseUint(c.HTTPPort, 10, 16)
	if err != nil || httpPort == 0 {
		return Config{}, errors.New("invalid HTTP_PORT")
	}
	grpcPort, err := strconv.ParseUint(c.GRPCPort, 10, 16)
	if err != nil || grpcPort == 0 || grpcPort == httpPort {
		return Config{}, errors.New("invalid or conflicting GRPC_PORT")
	}
	if c.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	enabled, err := strconv.ParseBool(os.Getenv("GRPC_TLS_ENABLED"))
	if err != nil {
		return Config{}, errors.New("invalid GRPC_TLS_ENABLED")
	}
	if enabled {
		c.CertFile = os.Getenv("GRPC_TLS_CERT_FILE")
		c.KeyFile = os.Getenv("GRPC_TLS_KEY_FILE")
		if c.CertFile == "" || c.KeyFile == "" {
			return Config{}, errors.New("GRPC_TLS_CERT_FILE and GRPC_TLS_KEY_FILE are required")
		}
	}
	c.Issuer = os.Getenv("OIDC_ISSUER")
	c.JWKS = os.Getenv("OIDC_JWKS_URL")
	c.ClientID = os.Getenv("OIDC_CLIENT_ID")
	return c, nil
}
