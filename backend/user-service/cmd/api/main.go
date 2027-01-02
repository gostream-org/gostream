package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	auth "github.com/gostream-org/gostream/contracts/authjwt"
	"github.com/gostream-org/gostream/user-service/internal/config"
	"github.com/gostream-org/gostream/user-service/internal/database"
	"github.com/gostream-org/gostream/user-service/internal/database/sqlc"
	"github.com/gostream-org/gostream/user-service/internal/server"
	"github.com/gostream-org/gostream/user-service/internal/user"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", "user-service"))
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
	verifier, err := auth.New(cfg.Issuer, cfg.JWKS, cfg.ClientID, "user-service")
	if err != nil {
		return err
	}
	rpc, err := server.NewGRPC(cfg, verifier, user.NewServer(sqlc.New(pool)))
	if err != nil {
		return err
	}
	return server.Run(ctx, cfg, server.NewRouter(pool), rpc)
}
