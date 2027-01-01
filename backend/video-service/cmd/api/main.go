package main

import (
	"context"
	"errors"
	auth "github.com/gostream-org/gostream/contracts/authjwt"
	videov1 "github.com/gostream-org/gostream/contracts/gen/video/v1"
	"github.com/gostream-org/gostream/video-service/db"
	"github.com/gostream-org/gostream/video-service/internal/outbox"
	"github.com/gostream-org/gostream/video-service/internal/processed"
	"github.com/gostream-org/gostream/video-service/internal/upload"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/segmentio/kafka-go"
	"google.golang.org/grpc"
	grpccredentials "google.golang.org/grpc/credentials"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

func main() {
	if err := run(); err != nil {
		slog.Error("video service stopped", "error", err)
		os.Exit(1)
	}
}
func run() error {
	for _, key := range []string{"DATABASE_URL", "OIDC_ISSUER", "OIDC_JWKS_URL", "OIDC_CLIENT_ID", "MINIO_ENDPOINT", "MINIO_ACCESS_KEY", "MINIO_SECRET_KEY", "MINIO_BUCKET"} {
		if os.Getenv(key) == "" {
			return errors.New("missing " + key)
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	startup, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	pool, err := pgxpool.New(startup, os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer pool.Close()
	if err = pool.Ping(startup); err != nil {
		return err
	}
	if err = db.Migrate(startup, pool); err != nil {
		return err
	}
	brokers := strings.Split(os.Getenv("KAFKA_BROKERS"), ",")
	for i, broker := range brokers {
		brokers[i] = strings.TrimSpace(broker)
		if brokers[i] == "" {
			return errors.New("KAFKA_BROKERS is required")
		}
	}
	writer := &kafka.Writer{Addr: kafka.TCP(brokers...), Balancer: &kafka.Hash{}, RequiredAcks: kafka.RequireAll, MaxAttempts: 1, WriteTimeout: 10 * time.Second, BatchTimeout: 10 * time.Millisecond}
	defer writer.Close()
	publishCtx, stopPublishing := context.WithCancel(ctx)
	publishingDone := make(chan struct{})
	go func() { defer close(publishingDone); (outbox.Publisher{Pool: pool, Writer: writer}).Run(publishCtx) }()
	defer func() { stopPublishing(); <-publishingDone }()
	resultsDone := make(chan struct{})
	go func() { defer close(resultsDone); processed.Run(publishCtx, pool, brokers) }()
	defer func() { stopPublishing(); <-resultsDone }()
	verify, err := auth.New(os.Getenv("OIDC_ISSUER"), os.Getenv("OIDC_JWKS_URL"), os.Getenv("OIDC_CLIENT_ID"), "video-service")
	if err != nil {
		return err
	}
	objects, err := minio.New(os.Getenv("MINIO_ENDPOINT"), &minio.Options{Creds: credentials.NewStaticV4(os.Getenv("MINIO_ACCESS_KEY"), os.Getenv("MINIO_SECRET_KEY"), ""), Secure: os.Getenv("MINIO_SECURE") == "true"})
	if err != nil {
		return err
	}
	bucket := os.Getenv("MINIO_BUCKET")
	exists, err := objects.BucketExists(startup, bucket)
	if err != nil {
		return err
	}
	if !exists {
		if err = objects.MakeBucket(startup, bucket, minio.MakeBucketOptions{}); err != nil {
			return err
		}
	}
	mux := http.NewServeMux()
	handler := upload.Handler{Verify: func(ctx context.Context, t string) (upload.Identity, error) {
		id, e := verify.Verify(ctx, t)
		return upload.Identity{Issuer: id.Issuer, Subject: id.Subject}, e
	}, Save: upload.Database(pool), Objects: objects, Bucket: bucket}
	opts := []grpc.ServerOption{grpc.MaxRecvMsgSize(70 << 10), grpc.StreamInterceptor(upload.StreamTimeout)}
	if os.Getenv("GRPC_TLS_ENABLED") == "true" {
		creds, e := grpccredentials.NewServerTLSFromFile(os.Getenv("GRPC_TLS_CERT_FILE"), os.Getenv("GRPC_TLS_KEY_FILE"))
		if e != nil {
			return e
		}
		opts = append(opts, grpc.Creds(creds))
	} else if os.Getenv("GRPC_TLS_ENABLED") != "false" {
		return errors.New("GRPC_TLS_ENABLED must be explicitly true or false")
	}
	rpc := grpc.NewServer(opts...)
	videov1.RegisterVideoServiceServer(rpc, &upload.RPCServer{Handler: handler})
	host := os.Getenv("GRPC_BIND_HOST")
	if host == "" {
		host = "127.0.0.1"
	}
	listener, err := net.Listen("tcp", net.JoinHostPort(host, "50052"))
	if err != nil {
		return err
	}
	defer listener.Close()
	defer rpc.Stop()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		c, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if pool.Ping(c) != nil {
			http.Error(w, "unavailable", 503)
			return
		}
		w.WriteHeader(200)
	})
	srv := &http.Server{Addr: ":8080", Handler: mux, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Minute, WriteTimeout: 10 * time.Minute, IdleTimeout: 60 * time.Second}
	done := make(chan error, 2)
	go func() { done <- srv.ListenAndServe() }()
	go func() { done <- rpc.Serve(listener) }()
	select {
	case err = <-done:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return srv.Shutdown(shutdown)
}
