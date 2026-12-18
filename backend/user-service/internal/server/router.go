package server

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/gostream-org/gostream/user-service/internal/config"
	"github.com/gostream-org/gostream/user-service/internal/health"
	"github.com/gostream-org/gostream/user-service/internal/middleware"
	"github.com/gostream-org/gostream/user-service/internal/user"
)

func Router(c config.Config, service *user.Service, db health.Pinger) http.Handler {
	router := chi.NewRouter()
	// Docker's wget --spider health check sends HEAD requests.
	router.Use(chimiddleware.GetHead)
	router.Use(middleware.Logging, middleware.Security, middleware.Origin(c.Origins))

	handler := user.NewHandler(service, c.SecureCookies)
	limiter := middleware.NewLimiter(10, time.Minute, c.TrustProxy)

	router.Route("/api", func(api chi.Router) {
		api.Get("/health", health.Handler(db))
		api.Get("/hello", func(w http.ResponseWriter, r *http.Request) {
			user.JSON(w, http.StatusOK, map[string]string{"message": "Hello from Go!"})
		})
		api.Route("/auth", func(auth chi.Router) {
			handler.Routes(auth, limiter.Wrap)
			auth.With(middleware.Auth(service)).Get("/me", func(w http.ResponseWriter, r *http.Request) {
				user.JSON(w, http.StatusOK, user.Response{User: middleware.CurrentUser(r)})
			})
		})
	})
	return router
}
