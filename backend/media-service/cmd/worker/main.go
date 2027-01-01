package main

import (
	"context"
	"errors"
	"github.com/gostream-org/gostream/contracts/events"
	"github.com/gostream-org/gostream/media-service/db"
	"github.com/gostream-org/gostream/media-service/internal/worker"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/segmentio/kafka-go"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

func main() {
	if err := run(); err != nil {
		slog.Error("media service stopped", "error", err)
		os.Exit(1)
	}
}
func run() error {
	for _, key := range []string{"DATABASE_URL", "KAFKA_BROKERS", "MINIO_ENDPOINT", "MINIO_ACCESS_KEY", "MINIO_SECRET_KEY", "MINIO_BUCKET"} {
		if os.Getenv(key) == "" {
			return errors.New("missing " + key)
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer pool.Close()
	startup, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	if err = db.Migrate(startup, pool); err != nil {
		return err
	}
	objects, err := minio.New(os.Getenv("MINIO_ENDPOINT"), &minio.Options{Creds: credentials.NewStaticV4(os.Getenv("MINIO_ACCESS_KEY"), os.Getenv("MINIO_SECRET_KEY"), ""), Secure: os.Getenv("MINIO_SECURE") == "true"})
	if err != nil {
		return err
	}
	brokers := strings.Split(os.Getenv("KAFKA_BROKERS"), ",")
	writer := &kafka.Writer{Addr: kafka.TCP(brokers...), RequiredAcks: kafka.RequireAll, Balancer: &kafka.Hash{}, WriteTimeout: 10 * time.Second}
	defer writer.Close()
	w := worker.Worker{Pool: pool, Objects: objects, Writer: writer, Bucket: os.Getenv("MINIO_BUCKET")}
	reader := kafka.NewReader(kafka.ReaderConfig{Brokers: brokers, Topic: events.VideoUploadedTopic, GroupID: "media-service", MinBytes: 1, MaxBytes: 1 << 20})
	defer reader.Close()
	slog.Info("media service consuming uploads")
	for ctx.Err() == nil {
		message, err := reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		for ctx.Err() == nil {
			err = w.Handle(ctx, message.Value)
			if err == nil {
				err = reader.CommitMessages(ctx, message)
			}
			if err == nil {
				break
			}
			slog.Warn("media task failed; retrying", "error", err)
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(5 * time.Second):
			}
		}
	}
	return nil
}
