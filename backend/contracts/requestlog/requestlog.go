// Package requestlog defines the log fields and correlation ID shared by HTTP and gRPC.
package requestlog

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const Header = "X-Request-ID"
const MetadataKey = "x-request-id"

var validID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

func requestID(values []string) string {
	if len(values) == 1 && validID.MatchString(values[0]) {
		return values[0]
	}
	var id [16]byte
	rand.Read(id[:])
	return hex.EncodeToString(id[:])
}

// OutgoingID also handles RPCs started outside of an HTTP request.
func OutgoingID(ctx context.Context) string {
	return requestID([]string{middleware.GetReqID(ctx)})
}

// Failure logs a stable operation name and error type. Raw errors can include
// database connection strings, SQL values or identity provider responses.
func Failure(ctx context.Context, operation string, err error) {
	if ctx.Err() == context.Canceled {
		return
	}
	logger := slog.With("request_id", middleware.GetReqID(ctx), "operation", operation, "error_type", fmt.Sprintf("%T", err))
	var dbErr interface{ SQLState() string }
	if errors.As(err, &dbErr) {
		logger = logger.With("sqlstate", dbErr.SQLState())
	}
	logger.ErrorContext(ctx, "operation failed")
}

func HTTP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		id := requestID(r.Header.Values(Header))
		ctx := context.WithValue(r.Context(), middleware.RequestIDKey, id)
		w.Header().Set(Header, id)
		writer := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(writer, r.WithContext(ctx))
		code := writer.Status()
		if code == 0 {
			code = http.StatusOK
			if ctx.Err() == context.Canceled {
				code = 499
			}
		}
		level := slog.LevelInfo
		if code >= 500 {
			level = slog.LevelError
		} else if code >= 400 {
			level = slog.LevelWarn
		}
		var route string
		if rc := chi.RouteContext(ctx); rc != nil {
			route = rc.RoutePattern()
		}
		if route == "/api/health" && code == http.StatusOK {
			level = slog.LevelDebug
		}
		slog.Log(ctx, level, "http request",
			"request_id", id, "protocol", "http", "method", r.Method, "route", route,
			"status", code, "duration_ms", time.Since(start).Seconds()*1000)
	})
}

func UnaryServer(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (res any, err error) {
	start := time.Now()
	id := requestID(metadata.ValueFromIncomingContext(ctx, MetadataKey))
	ctx = context.WithValue(ctx, middleware.RequestIDKey, id)
	defer func() {
		if recover() != nil {
			slog.ErrorContext(ctx, "handler panic", "request_id", id, "method", info.FullMethod)
			res = nil
			err = status.Error(codes.Internal, "internal error")
		}
		code := status.Code(err)
		slog.Log(ctx, GRPCLevel(code), "grpc request",
			"request_id", id, "protocol", "grpc", "method", info.FullMethod,
			"status", code.String(), "duration_ms", time.Since(start).Seconds()*1000)
	}()
	return next(ctx, req)
}

func GRPCLevel(code codes.Code) slog.Level {
	switch code {
	case codes.OK:
		return slog.LevelInfo
	case codes.Internal, codes.Unknown, codes.Unavailable, codes.DataLoss, codes.DeadlineExceeded:
		return slog.LevelError
	default:
		return slog.LevelWarn
	}
}
