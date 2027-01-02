package server

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/gostream-org/gostream/contracts/requestlog"

	"github.com/gostream-org/gostream/api-gateway/internal/auth"
	"github.com/gostream-org/gostream/api-gateway/internal/health"
	"github.com/gostream-org/gostream/api-gateway/internal/httpapi"
)

func NewRouter(db health.Pinger, sessions *auth.Sessions, videos ...http.Handler) http.Handler {
	r := chi.NewRouter()
	r.Use(requestlog.HTTP, recoverErrors, middleware.GetHead)
	r.NotFound(func(w http.ResponseWriter, _ *http.Request) { httpapi.Error(w, http.StatusNotFound) })
	r.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) { httpapi.Error(w, http.StatusMethodNotAllowed) })
	r.Get("/api/health", health.Handler(db))
	r.Get("/api/hello", func(w http.ResponseWriter, _ *http.Request) {
		httpapi.JSON(w, http.StatusOK, map[string]string{"message": "Hello from Go!"})
	})
	if sessions != nil {
		sessions.Routes(r)
		if len(videos) > 0 && videos[0] != nil {
			r.With(sessions.RequireUser).Method(http.MethodPost, "/api/v1/videos", videos[0])
		}
	} else {
		r.HandleFunc("/api/auth/*", unavailable)
		r.Get("/api/v1/users/me", unavailable)
	}
	return r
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

func unavailable(w http.ResponseWriter, _ *http.Request) { httpapi.Error(w, 503) }
