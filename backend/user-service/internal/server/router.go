package server

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/gostream-org/gostream/user-service/internal/auth"
	"github.com/gostream-org/gostream/user-service/internal/database/sqlc"
	"github.com/gostream-org/gostream/user-service/internal/health"
	"github.com/gostream-org/gostream/user-service/internal/httpapi"
	"github.com/gostream-org/gostream/user-service/internal/user"
)

func NewRouter(db health.Pinger, verifier *auth.Verifier, profiles *sqlc.Queries) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, logRequests, recoverErrors, middleware.GetHead)
	r.NotFound(func(w http.ResponseWriter, _ *http.Request) { httpapi.Error(w, http.StatusNotFound) })
	r.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) { httpapi.Error(w, http.StatusMethodNotAllowed) })
	r.Get("/api/health", health.Handler(db))
	r.Get("/api/hello", func(w http.ResponseWriter, _ *http.Request) {
		httpapi.JSON(w, http.StatusOK, map[string]string{"message": "Hello from Go!"})
	})
	r.With(verifier.RequireBearer).Get("/api/v1/users/me", user.Me(profiles))
	return r
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		writer := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(writer, r)
		slog.Info("http request", "request_id", middleware.GetReqID(r.Context()), "method", r.Method,
			"route", chi.RouteContext(r.Context()).RoutePattern(), "status", writer.Status(), "duration", time.Since(start))
	})
}

func recoverErrors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if cause := recover(); cause != nil {
				if cause == http.ErrAbortHandler {
					panic(cause)
				}
				slog.Error("handler panic", "request_id", middleware.GetReqID(r.Context()))
				if writer, ok := w.(middleware.WrapResponseWriter); ok && writer.Status() != 0 {
					panic(http.ErrAbortHandler)
				}
				httpapi.Error(w, http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
