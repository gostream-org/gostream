package proxy

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestUserProxy(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RequestURI() != "/api/v1/users/me" || r.Header.Get("Authorization") != "Bearer gateway" {
			t.Error("wrong upstream request")
		}
		for _, h := range []string{"Cookie", "X-User-Id", "X-Forwarded-For"} {
			if r.Header.Get(h) != "" {
				t.Errorf("forwarded %s", h)
			}
		}
		w.Header().Set("Set-Cookie", "unexpected=1")
		w.WriteHeader(200)
	}))
	defer upstream.Close()
	target, _ := url.Parse(upstream.URL)
	req := httptest.NewRequest("GET", "/api/v1/users/me?extra=1", nil)
	req.Header.Set("Authorization", "Bearer gateway")
	req.Header.Set("Cookie", "gostream_session=secret")
	req.Header.Set("X-User-Id", "99")
	req.Header.Set("X-Forwarded-For", "untrusted")
	w := httptest.NewRecorder()
	Users(target).ServeHTTP(w, req)
	if w.Code != 200 || w.Header().Get("Set-Cookie") != "" {
		t.Fatal("unexpected response")
	}
}
