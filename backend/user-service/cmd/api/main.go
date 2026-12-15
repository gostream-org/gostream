package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gostream-org/gostream/user-service/internal/config"
	"github.com/gostream-org/gostream/user-service/internal/database"
	"github.com/gostream-org/gostream/user-service/internal/server"
	"github.com/gostream-org/gostream/user-service/internal/user"
)

func main() {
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
	defer cancel()
	pool, err := database.Open(startup, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	service := user.NewService(user.NewRepository(pool), cfg.SessionTTL)
	return server.Run(ctx, cfg.Port, server.Router(cfg, service, pool))
}
