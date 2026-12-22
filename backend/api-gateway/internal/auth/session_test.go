package auth

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/go-chi/chi/v5"
	"golang.org/x/oauth2"
)

func TestSessionGuards(t *testing.T) {
	client := &Client{oauth: oauth2.Config{RedirectURL: "https://app.example/api/auth/callback", Endpoint: oauth2.Endpoint{AuthURL: "https://accounts.example/realms/gostream/protocol/openid-connect/auth"}}}
	r := chi.NewRouter()
	NewSessions(client, nil, http.NotFoundHandler()).Routes(r)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/api/auth/login", nil))
	if w.Code != 302 || len(w.Result().Cookies()) != 1 {
		t.Fatal("missing redirect or cookie")
	}
	cookie := w.Result().Cookies()[0]
	if !cookie.Secure || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.MaxAge != 300 {
		t.Fatal("unsafe login cookie")
	}
	target, err := url.Parse(w.Header().Get("Location"))
	if err != nil || target.Query().Get("state") != binding("state", cookie.Value) || target.Query().Get("code_challenge") != oauth2.S256ChallengeFromVerifier(cookie.Value) {
		t.Fatal("incorrect login binding")
	}
	for _, tc := range []struct {
		method, path, origin string
		status               int
	}{
		{"GET", "/api/auth/callback?state=bad", "", 400},
		{"GET", "/api/v1/users/me", "", 401},
		{"POST", "/api/auth/logout", "", 403},
		{"POST", "/api/auth/logout", "https://other.example", 403},
		{"POST", "/api/auth/logout", "https://app.example", 204},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.AddCookie(cookie)
		req.Header.Set("Origin", tc.origin)
		w = httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != tc.status || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s status %d", tc.path, w.Code)
		}
	}
}
