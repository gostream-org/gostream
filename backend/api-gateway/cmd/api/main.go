package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gostream-org/gostream/api-gateway/internal/auth"
	"github.com/gostream-org/gostream/api-gateway/internal/clients"
	"github.com/gostream-org/gostream/api-gateway/internal/config"
	"github.com/gostream-org/gostream/api-gateway/internal/database"
	"github.com/gostream-org/gostream/api-gateway/internal/handlers"
	"github.com/gostream-org/gostream/api-gateway/internal/server"
	userv1 "github.com/gostream-org/gostream/contracts/gen/user/v1"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", "api-gateway"))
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
	conn, err := clients.Connect(cfg.Users, cfg.CAFile)
	if err != nil {
		return err
	}
	defer conn.Close()
	users := userv1.NewUserServiceClient(conn)
	if len(os.Args) == 2 && os.Args[1] == "check-grpc" {
		return clients.Probe(ctx, users)
	}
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
	sessions := auth.NewSessions(client, store, handlers.Users(users))
	return server.Run(ctx, cfg.Port, server.NewRouter(pool, sessions))
}
