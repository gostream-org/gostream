package auth

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"golang.org/x/oauth2"

	"github.com/gostream-org/gostream/user-service/internal/database/sqlc"
	"github.com/gostream-org/gostream/user-service/internal/httpapi"
)

type Sessions struct {
	client *Client
	db     *sqlc.Queries
	origin string
	secure bool
}

func NewSessions(client *Client, db *sqlc.Queries) *Sessions {
	u, _ := url.Parse(client.oauth.RedirectURL)
	return &Sessions{client, db, u.Scheme + "://" + u.Host, u.Scheme == "https"}
}

func (s *Sessions) Routes(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Cache-Control", "no-store")
				w.Header().Set("Referrer-Policy", "no-referrer")
				next.ServeHTTP(w, r)
			})
		})
		r.Get("/api/auth/login", s.login)
		r.Get("/api/auth/register", s.login)
		r.Get("/api/auth/callback", s.callback)
		r.Post("/api/auth/logout", s.logout)
		r.With(s.RequireUser).Get("/api/v1/users/me", me)
	})
}

const (
	loginCookie   = "gostream_login"
	sessionCookie = "gostream_session"
)

func (s *Sessions) cookie(w http.ResponseWriter, name, value string, seconds int) {
	if s.secure {
		name = "__Host-" + name
	}
	http.SetCookie(w, &http.Cookie{Name: name, Value: value, Path: "/", HttpOnly: true, Secure: s.secure, SameSite: http.SameSiteLaxMode, MaxAge: seconds})
}

func (s *Sessions) read(r *http.Request, name string) string {
	if s.secure {
		name = "__Host-" + name
	}
	cookie, err := r.Cookie(name)
	if err != nil {
		return ""
	}
	return cookie.Value
}

func digest(value string) []byte {
	sum := sha256.Sum256([]byte(value))
	return sum[:]
}

// Bind state and nonce to the browser's random PKCE secret without exposing it.
func binding(label, verifier string) string {
	return base64.RawURLEncoding.EncodeToString(digest(label + ":" + verifier))
}

func (s *Sessions) login(w http.ResponseWriter, r *http.Request) {
	verifier := oauth2.GenerateVerifier()
	s.cookie(w, loginCookie, verifier, 300)
	target := s.client.AuthorizationURL(binding("state", verifier), binding("nonce", verifier), verifier)
	if r.URL.Path == "/api/auth/register" {
		target = strings.Replace(target, "/openid-connect/auth?", "/openid-connect/registrations?", 1)
	} else {
		target += "&prompt=login"
	}
	http.Redirect(w, r, target, http.StatusFound)
}

func (s *Sessions) callback(w http.ResponseWriter, r *http.Request) {
	verifier := s.read(r, loginCookie)
	q := r.URL.Query()
	if verifier == "" || subtle.ConstantTimeCompare([]byte(binding("state", verifier)), []byte(q.Get("state"))) != 1 {
		httpapi.Error(w, 400)
		return
	}
	s.cookie(w, loginCookie, "", -1)
	if q.Get("code") == "" {
		http.Redirect(w, r, "/login?error=login", 303)
		return
	}
	id, _, err := s.client.Exchange(r.Context(), q.Get("code"), binding("nonce", verifier), verifier)
	if err != nil {
		http.Redirect(w, r, "/login?error=login", 303)
		return
	}
	name := strings.TrimSpace(id.Name)
	if name == "" {
		name = "GoStream user"
	}
	token := oauth2.GenerateVerifier()
	ctx := r.Context()
	if err = s.db.ClearExpired(ctx); err != nil {
		httpapi.Error(w, 503)
		return
	}
	if old := s.read(r, sessionCookie); old != "" {
		if err = s.db.EndSession(ctx, digest(old)); err != nil {
			httpapi.Error(w, 503)
			return
		}
	}
	err = s.db.StartSession(ctx, sqlc.StartSessionParams{Issuer: id.Issuer, Subject: id.Subject, DisplayName: name, TokenHash: digest(token)})
	if err != nil {
		httpapi.Error(w, 503)
		return
	}
	s.cookie(w, sessionCookie, token, 1800)
	http.Redirect(w, r, "/", 303)
}

type profileKey struct{}
type Profile struct {
	ID          int64  `json:"id"`
	DisplayName string `json:"displayName"`
}

func (s *Sessions) RequireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := s.read(r, sessionCookie)
		if token == "" {
			httpapi.Error(w, 401)
			return
		}
		row, err := s.db.SessionProfile(r.Context(), digest(token))
		if errors.Is(err, pgx.ErrNoRows) {
			httpapi.Error(w, 401)
			return
		}
		if err != nil {
			httpapi.Error(w, 503)
			return
		}
		ctx := context.WithValue(r.Context(), profileKey{}, Profile{row.ID, row.DisplayName})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func me(w http.ResponseWriter, r *http.Request) {
	httpapi.JSON(w, 200, r.Context().Value(profileKey{}))
}

func (s *Sessions) logout(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Origin") != s.origin {
		httpapi.Error(w, 403)
		return
	}
	if token := s.read(r, sessionCookie); token != "" {
		if err := s.db.EndSession(r.Context(), digest(token)); err != nil {
			httpapi.Error(w, 503)
			return
		}
	}
	s.cookie(w, sessionCookie, "", -1)
	s.cookie(w, loginCookie, "", -1)
	w.WriteHeader(204)
}
