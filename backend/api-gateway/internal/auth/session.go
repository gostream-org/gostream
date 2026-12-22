package auth

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/gostream-org/gostream/contracts/requestlog"
	"golang.org/x/oauth2"

	"github.com/gostream-org/gostream/api-gateway/internal/httpapi"
)

type Sessions struct {
	client *Client
	db     *Store
	users  http.Handler
	origin string
	secure bool
}

func NewSessions(client *Client, db *Store, users http.Handler) *Sessions {
	u, _ := url.Parse(client.oauth.RedirectURL)
	return &Sessions{client, db, users, u.Scheme + "://" + u.Host, u.Scheme == "https"}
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
		r.With(s.sameOrigin).Post("/api/auth/logout", s.logout)
		write := r.With(s.sameOrigin, s.RequireUser)
		write.Post("/api/auth/email", s.accountAction("UPDATE_EMAIL"))
		write.Post("/api/auth/password", s.accountAction("UPDATE_PASSWORD"))
		write.Method(http.MethodPatch, "/api/v1/users/me", s.users)
		r.With(s.RequireUser).Method(http.MethodGet, "/api/v1/users/me", s.users)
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

func (s *Sessions) sameOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") != s.origin {
			httpapi.Error(w, http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Sessions) accountAction(action string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		verifier := oauth2.GenerateVerifier()
		s.cookie(w, loginCookie, verifier, 300)
		state := binding("account:"+s.read(r, sessionCookie), verifier)
		target := s.client.AuthorizationURL(state, binding("nonce", verifier), verifier)
		http.Redirect(w, r, target+"&kc_action="+action, http.StatusSeeOther)
	}
}

func (s *Sessions) callback(w http.ResponseWriter, r *http.Request) {
	verifier := s.read(r, loginCookie)
	q := r.URL.Query()
	session := s.read(r, sessionCookie)
	account := session != "" && subtle.ConstantTimeCompare([]byte(binding("account:"+session, verifier)), []byte(q.Get("state"))) == 1
	if verifier == "" || !account && subtle.ConstantTimeCompare([]byte(binding("state", verifier)), []byte(q.Get("state"))) != 1 {
		httpapi.Error(w, 400)
		return
	}
	s.cookie(w, loginCookie, "", -1)
	failure := "/login?error=login"
	destination := "/"
	if account {
		failure = "/profile?error=account"
		destination = "/profile"
	}
	if q.Get("code") == "" {
		http.Redirect(w, r, failure, 303)
		return
	}
	_, credentials, err := s.client.Exchange(r.Context(), q.Get("code"), binding("nonce", verifier), verifier)
	if err != nil {
		requestlog.Failure(r.Context(), "oidc.exchange", err)
		http.Redirect(w, r, failure, 303)
		return
	}
	if !credentials.Valid() || credentials.Expiry.IsZero() || !strings.EqualFold(credentials.TokenType, "Bearer") {
		httpapi.Error(w, 502)
		return
	}
	token := oauth2.GenerateVerifier()
	err = s.db.start(r.Context(), s.read(r, sessionCookie), token, credentials)
	if err != nil {
		requestlog.Failure(r.Context(), "session.start", err)
		httpapi.Error(w, 503)
		return
	}
	s.cookie(w, sessionCookie, token, 1800)
	http.Redirect(w, r, destination, 303)
}

func (s *Sessions) RequireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := s.read(r, sessionCookie)
		if token == "" {
			httpapi.Error(w, 401)
			return
		}
		access, err := s.db.access(r.Context(), token, s.client.refresh)
		if errors.Is(err, errUnauthorized) {
			httpapi.Error(w, 401)
			return
		}
		if err != nil {
			requestlog.Failure(r.Context(), "session.access", err)
			httpapi.Error(w, 503)
			return
		}
		next.ServeHTTP(w, r.WithContext(WithAccessToken(r.Context(), access)))
	})
}

func (s *Sessions) logout(w http.ResponseWriter, r *http.Request) {
	if token := s.read(r, sessionCookie); token != "" {
		if err := s.db.end(r.Context(), token); err != nil {
			requestlog.Failure(r.Context(), "session.end", err)
			httpapi.Error(w, 503)
			return
		}
	}
	s.cookie(w, sessionCookie, "", -1)
	s.cookie(w, loginCookie, "", -1)
	w.WriteHeader(204)
}
