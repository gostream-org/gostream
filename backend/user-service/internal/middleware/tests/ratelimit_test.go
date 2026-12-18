package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gostream-org/gostream/user-service/internal/middleware"
)

func TestRateLimitIgnoresSpoofedProxyHeaders(t *testing.T) {
	handler := middleware.NewLimiter(2, time.Minute, false).Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	for i := 0; i < 3; i++ {
		req := httptest.NewRequest("POST", "/api/auth/login", nil)
		req.RemoteAddr = "192.0.2.1:1234"
		req.Header.Set("X-Real-IP", []string{"1.1.1.1", "2.2.2.2", "3.3.3.3"}[i])
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		want := 204
		if i == 2 {
			want = 429
			if rec.Header().Get("Retry-After") == "" {
				t.Error("missing retry-after")
			}
		}
		if rec.Code != want {
			t.Fatalf("attempt %d: %d", i, rec.Code)
		}
	}
	req := httptest.NewRequest("POST", "/api/auth/login", nil)
	req.RemoteAddr = "192.0.2.2:1234"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != 204 {
		t.Fatal("different IP blocked")
	}
}
func TestRateLimitResets(t *testing.T) {
	handler := middleware.NewLimiter(1, time.Millisecond, false).Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	req := httptest.NewRequest("POST", "/api/auth/login", nil)
	handler.ServeHTTP(httptest.NewRecorder(), req)
	time.Sleep(5 * time.Millisecond)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != 204 {
		t.Fatal("limit did not reset")
	}
}
