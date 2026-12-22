package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHelloEndpoint(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/hello", nil)
	recorder := httptest.NewRecorder()
	NewRouter(fakeDB{}).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}

	var body map[string]string
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got := body["message"]; got != "Hello from Go!" {
		t.Errorf("message = %q, want %q", got, "Hello from Go!")
	}
}

type fakeDB struct{ err error }

func (db fakeDB) Ping(context.Context) error { return db.err }

func TestRoutes(t *testing.T) {
	for _, tc := range []struct {
		method, path string
		dbErr        error
		status       int
		body         string
	}{
		{"GET", "/api/health", nil, 200, `{"status":"ok"}`},
		{"GET", "/api/health", errors.New("private details"), 503, `{"status":"unavailable"}`},
		{"GET", "/api/v1/users/me", nil, 404, `{"error":"Not Found"}`},
		{"GET", "/unknown", nil, 404, `{"error":"Not Found"}`},
		{"POST", "/api/hello", nil, 405, `{"error":"Method Not Allowed"}`},
	} {
		w := httptest.NewRecorder()
		NewRouter(fakeDB{tc.dbErr}).ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != tc.status || strings.TrimSpace(w.Body.String()) != tc.body || w.Header().Get("Content-Type") != "application/json" {
			t.Errorf("%s %s: %d %s", tc.method, tc.path, w.Code, w.Body.String())
		}
	}
}

func TestDockerHealthProbe(t *testing.T) {
	w := httptest.NewRecorder()
	NewRouter(fakeDB{}).ServeHTTP(w, httptest.NewRequest(http.MethodHead, "/api/health", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("HEAD health status = %d", w.Code)
	}
}
