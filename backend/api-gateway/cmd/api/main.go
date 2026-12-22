package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gostream-org/gostream/api-gateway/internal/auth"
	"github.com/gostream-org/gostream/api-gateway/internal/config"
	"github.com/gostream-org/gostream/api-gateway/internal/database"
	"github.com/gostream-org/gostream/api-gateway/internal/proxy"
	"github.com/gostream-org/gostream/api-gateway/internal/server"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("API gateway stopped", "error", err)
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
	client, err := auth.New(ctx, cfg.OIDC)
	if err != nil {
		return err
	}
	store, err := auth.NewStore(pool, cfg.SessionKey)
	if err != nil {
		return err
	}
	sessions := auth.NewSessions(client, store, proxy.Users(cfg.Users))
	return server.Run(ctx, cfg.Port, server.NewRouter(pool, sessions))
}
