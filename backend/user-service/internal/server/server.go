package server

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"time"

	userv1 "github.com/gostream-org/gostream/contracts/gen/user/v1"
	"github.com/gostream-org/gostream/user-service/internal/auth"
	"github.com/gostream-org/gostream/user-service/internal/config"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/status"
)

func logRPC(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (res any, err error) {
	start := time.Now()
	defer func() {
		if recover() != nil {
			res = nil
			err = status.Error(codes.Internal, "internal error")
		}
		slog.Info("grpc request", "method", info.FullMethod, "status", status.Code(err).String(), "duration", time.Since(start))
	}()
	return next(ctx, req)
}

func NewGRPC(cfg config.Config, v *auth.Verifier, users userv1.UserServiceServer) (*grpc.Server, error) {
	opts := []grpc.ServerOption{grpc.ChainUnaryInterceptor(logRPC, v.UnaryInterceptor())}
	if cfg.CertFile != "" {
		creds, err := credentials.NewServerTLSFromFile(cfg.CertFile, cfg.KeyFile)
		if err != nil {
			return nil, err
		}
		opts = append(opts, grpc.Creds(creds))
	}
	rpc := grpc.NewServer(opts...)
	userv1.RegisterUserServiceServer(rpc, users)
	return rpc, nil
}

func Run(ctx context.Context, cfg config.Config, handler http.Handler, rpc *grpc.Server) error {
	rpcListener, err := net.Listen("tcp", net.JoinHostPort(cfg.GRPCHost, cfg.GRPCPort))
	if err != nil {
		return err
	}
	defer rpcListener.Close()
	httpListener, err := net.Listen("tcp", ":"+cfg.HTTPPort)
	if err != nil {
		return err
	}
	defer httpListener.Close()
	srv := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 1 << 16}
	done := make(chan error, 2)
	go func() { done <- rpc.Serve(rpcListener) }()
	go func() { done <- srv.Serve(httpListener) }()
	slog.Info("user service listening", "grpc", rpcListener.Addr(), "http", httpListener.Addr())
	select {
	case err = <-done:
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	stopped := make(chan struct{})
	go func() { rpc.GracefulStop(); close(stopped) }()
	httpErr := srv.Shutdown(shutdown)
	if httpErr != nil {
		_ = srv.Close()
	}
	select {
	case <-stopped:
	case <-shutdown.Done():
		rpc.Stop()
	}
	if err != nil {
		return err
	}
	return httpErr
}
