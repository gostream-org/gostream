package middleware

import (
	"context"
	"net/http"

	"github.com/gostream-org/gostream/user-service/internal/user"
)

type Authenticator interface {
	Authenticate(context.Context, string) (user.User, error)
}
type userKey struct{}

func CurrentUser(r *http.Request) user.User {
	u, _ := r.Context().Value(userKey{}).(user.User)
	return u
}
func Auth(auth Authenticator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			cookie, err := r.Cookie(user.CookieName)
			if err != nil {
				user.Fail(w, user.ErrUnauthorized)
				return
			}
			u, err := auth.Authenticate(r.Context(), cookie.Value)
			if err != nil {
				user.Fail(w, err)
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, u)))
		})
	}
}

// Origin rejects cross-site mutations. JSON-only POST handlers also prevent
// cross-origin HTML forms from bypassing the Origin check on legacy clients.
func Origin(allowed []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "GET" && r.Method != "HEAD" && r.Method != "OPTIONS" {
				origin := r.Header.Get("Origin")
				ok := origin == "" && r.Header.Get("Sec-Fetch-Site") != "cross-site"
				for _, value := range allowed {
					if value != "" && origin == value {
						ok = true
					}
				}
				if !ok {
					user.JSON(w, 403, user.ErrorResponse{Error: "Request origin is not allowed."})
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}
