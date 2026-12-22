package auth

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/gostream-org/gostream/api-gateway/internal/database"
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
		{"PATCH", "/api/v1/users/me", "https://app.example", 401},
		{"PATCH", "/api/v1/users/me", "https://other.example", 403},
		{"POST", "/api/auth/email", "https://app.example", 401},
		{"POST", "/api/auth/password", "https://other.example", 403},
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

func TestRefreshBeforeProfile(t *testing.T) {
	url := os.Getenv("TEST_SESSION_DATABASE_URL")
	if url == "" {
		t.Skip("requires disposable session database")
	}
	pool, err := database.Open(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	store, err := NewStore(pool, make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	session := oauth2.GenerateVerifier()
	if err := store.start(t.Context(), "", session, &oauth2.Token{AccessToken: "stale", RefreshToken: "rotate", Expiry: time.Now().Add(-time.Minute)}); err != nil {
		t.Fatal(err)
	}
	defer store.end(t.Context(), session)
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.PostFormValue("grant_type") != "refresh_token" || r.PostFormValue("refresh_token") != "rotate" {
			t.Error("bad refresh request")
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"access_token":"fresh","refresh_token":"rotated","expires_in":300,"token_type":"Bearer"}`)
	}))
	defer provider.Close()
	client := &Client{http: provider.Client(), oauth: oauth2.Config{RedirectURL: "http://localhost:3000/api/auth/callback", Endpoint: oauth2.Endpoint{TokenURL: provider.URL}}}
	sessions := NewSessions(client, store, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if AccessToken(r.Context()) != "fresh" {
			t.Error("wrong token in profile context")
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	router := chi.NewRouter()
	sessions.Routes(router)
	req := httptest.NewRequest("GET", "/api/v1/users/me", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: session})
	req.Header.Set("Authorization", "Bearer attacker")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != 204 {
		t.Fatal(w.Code)
	}
}

func TestAccountActionBinding(t *testing.T) {
	client := &Client{oauth: oauth2.Config{RedirectURL: "http://localhost:3000/api/auth/callback", Endpoint: oauth2.Endpoint{AuthURL: "https://accounts.example/auth"}}}
	s := NewSessions(client, nil, http.NotFoundHandler())
	for _, action := range []string{"UPDATE_PASSWORD", "UPDATE_EMAIL"} {
		r := httptest.NewRequest("POST", "/", nil)
		r.AddCookie(&http.Cookie{Name: sessionCookie, Value: "session"})
		w := httptest.NewRecorder()
		s.accountAction(action)(w, r)
		target, err := w.Result().Location()
		if err != nil || w.Code != 303 || target.Query().Get("kc_action") != action {
			t.Fatal("invalid action redirect", err)
		}
		cookie := w.Result().Cookies()[0]
		for _, session := range []string{"other", "session"} {
			callback := httptest.NewRequest("GET", "/api/auth/callback?state="+target.Query().Get("state")+"&error=access_denied", nil)
			callback.AddCookie(cookie)
			callback.AddCookie(&http.Cookie{Name: sessionCookie, Value: session})
			w = httptest.NewRecorder()
			s.callback(w, callback)
			if session == "other" && w.Code != 400 {
				t.Fatal("accepted different session")
			}
			if session == "session" && w.Header().Get("Location") != "/profile?error=account" {
				t.Fatal("missing profile redirect")
			}
		}
	}
}
