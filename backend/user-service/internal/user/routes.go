package user

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// Routes mounts public authentication endpoints under the caller's /api/auth group.
func (h *Handler) Routes(router chi.Router, limit func(http.Handler) http.Handler) {
	router.With(limit).Post("/register", h.Register)
	router.With(limit).Post("/login", h.Login)
	router.Post("/logout", h.Logout)
}
