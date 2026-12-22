package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/gostream-org/gostream/api-gateway/internal/auth"
	"github.com/gostream-org/gostream/api-gateway/internal/clients"
	userv1 "github.com/gostream-org/gostream/contracts/gen/user/v1"
	"github.com/gostream-org/gostream/contracts/requestlog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

type upstream struct {
	userv1.UnimplementedUserServiceServer
	t *testing.T
}

func (s upstream) GetMe(ctx context.Context, req *userv1.GetMeRequest) (*userv1.GetMeResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	values := md.Get("authorization")
	if len(values) == 0 {
		return nil, status.Error(codes.Unauthenticated, "missing")
	}
	if len(values) != 1 || values[0] != "Bearer fresh" {
		s.t.Error("wrong credentials")
	}
	if ids := md.Get(requestlog.MetadataKey); len(ids) != 1 || ids[0] != "trace-123" || middleware.GetReqID(ctx) != "trace-123" {
		s.t.Error("request ID not propagated")
	}
	for key, entries := range md {
		if key == "cookie" || (strings.HasPrefix(key, "x-") && key != requestlog.MetadataKey) || strings.Contains(strings.Join(entries, ","), "secret") {
			s.t.Errorf("unexpected metadata %q", key)
		}
	}
	if deadline, ok := ctx.Deadline(); !ok || time.Until(deadline) > 5100*time.Millisecond {
		s.t.Error("missing deadline")
	}
	result := &userv1.GetMeResponse{PublicId: "be329b0c-39d5-47cb-bcd2-44d26ef02235", DisplayName: "Anna", Email: "anna@example.org"}
	if req.IncludeUploads {
		result.Uploads = []*userv1.Upload{{Id: 7, Title: "Weekend"}}
	}
	return result, nil
}

func TestUsers(t *testing.T) {
	listener := bufconn.Listen(1024 * 1024)
	server := grpc.NewServer(grpc.UnaryInterceptor(requestlog.UnaryServer))
	userv1.RegisterUserServiceServer(server, upstream{t: t})
	go server.Serve(listener)
	defer server.Stop()
	conn, err := grpc.NewClient("passthrough:///test", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	client := userv1.NewUserServiceClient(conn)
	if err := clients.Probe(t.Context(), client); err != nil {
		t.Fatal(err)
	}
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
	defer slog.SetDefault(previous)
	ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("refresh", "secret", "authorization", "Bearer secret", "x-request-id", "secret"))
	req := httptest.NewRequestWithContext(auth.WithAccessToken(ctx, "fresh"), "GET", "/api/v1/users/me?extra=1", nil)
	req.Header.Set("Authorization", "Bearer secret")
	req.Header.Set("Cookie", "gostream_session=secret")
	req.Header.Set("X-User-Id", "99")
	req.Header.Set("X-Request-ID", "trace-123")
	req.Header.Set("X-Forwarded-For", "untrusted")
	w := httptest.NewRecorder()
	requestlog.HTTP(Users(client)).ServeHTTP(w, req)
	if w.Header().Get("X-Request-ID") != "trace-123" || strings.Contains(logs.String(), "secret") || strings.Contains(logs.String(), "fresh") {
		t.Fatal("missing response ID or logged credentials")
	}
	decoder := json.NewDecoder(&logs)
	for _, protocol := range []string{"grpc", "http"} {
		var record map[string]any
		if err := decoder.Decode(&record); err != nil {
			t.Fatal(err)
		}
		if record["request_id"] != "trace-123" || record["protocol"] != protocol || record["duration_ms"] == nil || record["level"] != "INFO" {
			t.Fatal(record)
		}
	}
	if w.Code != 200 || strings.TrimSpace(w.Body.String()) != `{"id":"be329b0c-39d5-47cb-bcd2-44d26ef02235","displayName":"Anna","email":"anna@example.org"}` || w.Header().Get("Set-Cookie") != "" {
		t.Fatal(w.Code, w.Body.String())
	}
	req.URL.RawQuery = "include=uploads"
	w = httptest.NewRecorder()
	requestlog.HTTP(Users(client)).ServeHTTP(w, req)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"uploads":[{"id":7,"title":"Weekend"}]`) {
		t.Fatal(w.Code, w.Body.String())
	}
}

type legacyClient struct{ userv1.UserServiceClient }

func (legacyClient) GetMe(context.Context, *userv1.GetMeRequest, ...grpc.CallOption) (*userv1.GetMeResponse, error) {
	return &userv1.GetMeResponse{DisplayName: "Anna"}, nil
}

func TestMissingPublicID(t *testing.T) {
	w := httptest.NewRecorder()
	ctx := auth.WithAccessToken(t.Context(), "fresh")
	Users(legacyClient{})(w, httptest.NewRequestWithContext(ctx, "GET", "/", nil))
	if w.Code != http.StatusBadGateway {
		t.Fatal(w.Code, w.Body.String())
	}
}

type failingClient struct {
	userv1.UserServiceClient
	code codes.Code
}

func (c failingClient) GetMe(ctx context.Context, _ *userv1.GetMeRequest, _ ...grpc.CallOption) (*userv1.GetMeResponse, error) {
	if c.code == codes.DeadlineExceeded {
		<-ctx.Done()
		return nil, status.FromContextError(ctx.Err()).Err()
	}
	return nil, status.Error(c.code, "private details")
}

func TestErrors(t *testing.T) {
	for code, want := range map[codes.Code]int{codes.InvalidArgument: 400, codes.Unauthenticated: 401, codes.PermissionDenied: 403, codes.NotFound: 404, codes.AlreadyExists: 409, codes.ResourceExhausted: 429, codes.Internal: 500, codes.Unavailable: 503, codes.DeadlineExceeded: 504, codes.Unknown: 500} {
		ctx, cancel := context.WithTimeout(auth.WithAccessToken(t.Context(), "fresh"), 25*time.Millisecond)
		w := httptest.NewRecorder()
		Users(failingClient{code: code})(w, httptest.NewRequestWithContext(ctx, "GET", "/", nil))
		cancel()
		if w.Code != want || !strings.Contains(w.Body.String(), http.StatusText(want)) || strings.Contains(w.Body.String(), "private") {
			t.Errorf("%v: %d %s", code, w.Code, w.Body.String())
		}
	}
	ctx, cancel := context.WithCancel(auth.WithAccessToken(t.Context(), "fresh"))
	cancel()
	w := httptest.NewRecorder()
	Users(failingClient{code: codes.DeadlineExceeded})(w, httptest.NewRequestWithContext(ctx, "GET", "/", nil))
	if w.Body.Len() != 0 {
		t.Fatal("response after cancellation")
	}
}

func TestUpstreamFailureLogs(t *testing.T) {
	var logs bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)).With("service", "api-gateway"))
	defer slog.SetDefault(prev)
	r := httptest.NewRequestWithContext(auth.WithAccessToken(t.Context(), "secret"), "GET", "/api/v1/users/me", nil)
	w := httptest.NewRecorder()
	requestlog.HTTP(Users(failingClient{code: codes.Unavailable})).ServeHTTP(w, r)
	id := w.Header().Get(requestlog.Header)
	if id == "" || w.Code != 503 || strings.Contains(logs.String(), "private details") || strings.Contains(logs.String(), "secret") {
		t.Fatal("unsafe or incomplete failure response")
	}
	decoder := json.NewDecoder(&logs)
	for _, want := range []any{"Unavailable", float64(503)} {
		var line map[string]any
		if err := decoder.Decode(&line); err != nil {
			t.Fatal(err)
		}
		if line["request_id"] != id || line["service"] != "api-gateway" || line["status"] != want || line["level"] != "ERROR" || line["duration_ms"] == nil {
			t.Fatal(line)
		}
	}
}
