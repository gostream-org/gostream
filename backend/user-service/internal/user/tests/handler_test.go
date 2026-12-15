package user_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gostream-org/gostream/user-service/internal/config"
	"github.com/gostream-org/gostream/user-service/internal/server"
	"github.com/gostream-org/gostream/user-service/internal/testutil"
	"github.com/gostream-org/gostream/user-service/internal/user"
)

func newAPI(t *testing.T) *httptest.Server {
	t.Helper()
	s := user.NewService(testutil.NewMemoryRepository(), time.Hour)
	ts := httptest.NewServer(server.Router(config.Config{Origins: []string{"http://localhost:3000"}}, s, testutil.Healthy{}))
	t.Cleanup(ts.Close)
	return ts
}
func request(t *testing.T, ts *httptest.Server, method, path, body string, cookie *http.Cookie) *http.Response {
	t.Helper()
	req, err := http.NewRequest(method, ts.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	response, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { response.Body.Close() })
	return response
}
func TestAuthenticationHTTPFlow(t *testing.T) {
	ts := newAPI(t)
	registered := request(t, ts, "POST", "/api/auth/register", `{"displayName":"Alex","email":"alex@example.com","password":"valid-password"}`, nil)
	if registered.StatusCode != 201 {
		t.Fatalf("registration: %d", registered.StatusCode)
	}
	cookies := registered.Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteLaxMode {
		t.Fatal("session cookie missing protections")
	}
	cookie := cookies[0]
	data, _ := io.ReadAll(registered.Body)
	if bytes.Contains(data, []byte("password")) || bytes.Contains(data, []byte(cookie.Value)) {
		t.Fatal("response leaked credentials")
	}
	var result user.Response
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	me := request(t, ts, "GET", "/api/auth/me", "", cookie)
	if me.StatusCode != 200 {
		t.Fatalf("me: %d", me.StatusCode)
	}
	if me.Header.Get("Cache-Control") != "no-store" {
		t.Fatal("auth response can be cached")
	}
	logout := request(t, ts, "POST", "/api/auth/logout", `{}`, cookie)
	if logout.StatusCode != 204 || logout.Cookies()[0].MaxAge != -1 {
		t.Fatal("logout did not expire cookie")
	}
	if got := request(t, ts, "GET", "/api/auth/me", "", cookie).StatusCode; got != 401 {
		t.Fatalf("revoked cookie accepted: %d", got)
	}
	login := request(t, ts, "POST", "/api/auth/login", `{"email":"alex@example.com","password":"valid-password"}`, nil)
	if login.StatusCode != 200 {
		t.Fatalf("login: %d", login.StatusCode)
	}
	if got := request(t, ts, "POST", "/api/auth/login", `{"email":"alex@example.com","password":"wrong-password"}`, nil).StatusCode; got != 401 {
		t.Fatalf("wrong password: %d", got)
	}
}
func TestRejectMalformedAndOversizedJSON(t *testing.T) {
	ts := newAPI(t)
	for _, body := range []string{`{`, `{}`, `{"unknown":true}`, `{} {}`, `{"email":"` + strings.Repeat("x", 9000) + `"}`} {
		if status := request(t, ts, "POST", "/api/auth/register", body, nil).StatusCode; status != 400 {
			t.Fatalf("invalid body got %d", status)
		}
	}
	req, _ := http.NewRequest("POST", ts.URL+"/api/auth/register", strings.NewReader("email=a@b.com"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 415 {
		t.Fatalf("form accepted: %d", res.StatusCode)
	}
}
func TestRejectCrossOriginMutation(t *testing.T) {
	ts := newAPI(t)
	req, _ := http.NewRequest("POST", ts.URL+"/api/auth/logout", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://evil.example")
	res, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 403 {
		t.Fatalf("CSRF accepted: %d", res.StatusCode)
	}
}
func TestHealthAndUnauthenticatedMe(t *testing.T) {
	ts := newAPI(t)
	if got := request(t, ts, "GET", "/api/health", "", nil).StatusCode; got != 200 {
		t.Fatalf("health: %d", got)
	}
	if got := request(t, ts, "GET", "/api/auth/me", "", nil).StatusCode; got != 401 {
		t.Fatalf("missing cookie: %d", got)
	}
}

func TestRouterMethodsAndHealthProbe(t *testing.T) {
	ts := newAPI(t)
	for _, tc := range []struct {
		method string
		path   string
		status int
	}{
		{http.MethodHead, "/api/health", http.StatusOK},
		{http.MethodGet, "/api/auth/login", http.StatusMethodNotAllowed},
		{http.MethodPost, "/api/auth/me", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/missing", http.StatusNotFound},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			res := request(t, ts, tc.method, tc.path, "", nil)
			if res.StatusCode != tc.status {
				t.Fatalf("status = %d, want %d", res.StatusCode, tc.status)
			}
			if tc.method == http.MethodHead {
				body, err := io.ReadAll(res.Body)
				if err != nil || len(body) != 0 {
					t.Fatal("HEAD health probe must return no body")
				}
			}
		})
	}
}
