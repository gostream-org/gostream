package requestlog

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func capture(t *testing.T) *bytes.Buffer {
	t.Helper()
	buf := new(bytes.Buffer)
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return buf
}

func TestHTTP(t *testing.T) {
	logs := capture(t)
	r := chi.NewRouter()
	r.Use(HTTP)
	r.Get("/api/health", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) })
	r.Get("/items/{id}", func(w http.ResponseWriter, r *http.Request) {
		if middleware.GetReqID(r.Context()) != w.Header().Get(Header) {
			t.Fatal("mismatched ID")
		}
		w.WriteHeader(503)
	})
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/api/health", nil))
	if logs.Len() != 0 {
		t.Fatal("healthy probe logged at info")
	}
	seen := map[string]bool{}
	for _, values := range [][]string{nil, {"a", "b"}, {"Bearer secret"}, {strings.Repeat("x", 65)}, {"abc-123"}} {
		req := httptest.NewRequest("GET", "/items/secret?code=secret", nil)
		for _, v := range values {
			req.Header.Add(Header, v)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		id := w.Header().Get(Header)
		if seen[id] || !validID.MatchString(id) || (len(values) == 1 && values[0] == "abc-123" && id != "abc-123") {
			t.Fatal("invalid request ID")
		}
		seen[id] = true
		var line map[string]any
		if strings.Contains(logs.String(), "secret") || json.Unmarshal(logs.Bytes(), &line) != nil || line["request_id"] != id || line["level"] != "ERROR" || line["route"] != "/items/{id}" {
			t.Fatal("invalid HTTP log")
		}
		logs.Reset()
	}
}

func TestRPCFailures(t *testing.T) {
	for _, tc := range []struct {
		code  codes.Code
		level string
		ids   []string
	}{
		{codes.Unauthenticated, "WARN", nil}, {codes.Unavailable, "ERROR", []string{"trace-1"}}, {codes.Internal, "ERROR", []string{"a", "b"}},
	} {
		t.Run(tc.code.String(), func(t *testing.T) {
			logs := capture(t)
			ctx := metadata.NewIncomingContext(t.Context(), metadata.MD{MetadataKey: tc.ids})
			var id string
			_, err := UnaryServer(ctx, nil, &grpc.UnaryServerInfo{FullMethod: "/service/Method"}, func(ctx context.Context, _ any) (any, error) {
				id = middleware.GetReqID(ctx)
				if tc.code == codes.Internal {
					panic("secret")
				}
				if tc.code == codes.Unavailable {
					Failure(ctx, "profile.lookup", errors.New("secret"))
				}
				return nil, status.Error(tc.code, "secret")
			})
			if !validID.MatchString(id) || (len(tc.ids) == 1 && id != tc.ids[0]) || status.Code(err) != tc.code || strings.Contains(logs.String(), "secret") {
				t.Fatal("unsafe or malformed RPC log")
			}
			lines := strings.Split(strings.TrimSpace(logs.String()), "\n")
			for i, raw := range lines {
				var line map[string]any
				if json.Unmarshal([]byte(raw), &line) != nil || line["request_id"] != id || line["level"] != tc.level {
					t.Fatal(raw)
				}
				if i == len(lines)-1 && line["status"] != tc.code.String() {
					t.Fatal(raw)
				}
			}
		})
	}
}
