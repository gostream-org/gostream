package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gostream-org/gostream/user-service/internal/auth"
	"github.com/gostream-org/gostream/user-service/internal/config"
	"github.com/gostream-org/gostream/user-service/internal/database"
	"github.com/gostream-org/gostream/user-service/internal/database/sqlc"
	"github.com/gostream-org/gostream/user-service/internal/server"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("user service stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	startup, cancel := context.WithTimeout(ctx, 30*time.Second)
	pool, err := database.Open(startup, cfg.DatabaseURL)
	cancel()
	if err != nil {
		return err
	}
	defer pool.Close()
	var sessions *auth.Sessions
	if cfg.OIDC != nil {
		client, err := auth.New(ctx, *cfg.OIDC)
		if err != nil {
			return err
		}
		sessions = auth.NewSessions(client, sqlc.New(pool))
		slog.Info("OIDC discovery completed", "issuer", cfg.OIDC.Issuer)
	}
	return server.Run(ctx, cfg.Port, server.NewRouter(pool, sessions))
}
