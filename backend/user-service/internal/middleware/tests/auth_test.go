package middleware_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gostream-org/gostream/user-service/internal/middleware"
	"github.com/gostream-org/gostream/user-service/internal/user"
)

type authStub struct{}

func (authStub) Authenticate(_ context.Context, token string) (user.User, error) {
	if token != "valid" {
		return user.User{}, user.ErrUnauthorized
	}
	return user.User{ID: 42}, nil
}
func TestAuthMiddleware(t *testing.T) {
	handler := middleware.Auth(authStub{})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if middleware.CurrentUser(r).ID != 42 {
			t.Error("user missing from context")
		}
		w.WriteHeader(204)
	}))
	for _, token := range []string{"", "invalid", "valid"} {
		req := httptest.NewRequest("GET", "/api/auth/me", nil)
		if token != "" {
			req.AddCookie(&http.Cookie{Name: user.CookieName, Value: token})
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		want := 401
		if token == "valid" {
			want = 204
		}
		if rec.Code != want {
			t.Fatalf("token %q: %d", token, rec.Code)
		}
	}
}
