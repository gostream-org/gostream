package handlers

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gostream-org/gostream/api-gateway/internal/auth"
	"github.com/gostream-org/gostream/api-gateway/internal/clients"
	userv1 "github.com/gostream-org/gostream/contracts/gen/user/v1"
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

func (s upstream) GetMe(ctx context.Context, _ *userv1.GetMeRequest) (*userv1.GetMeResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	values := md.Get("authorization")
	if len(values) == 0 {
		return nil, status.Error(codes.Unauthenticated, "missing")
	}
	if len(values) != 1 || values[0] != "Bearer fresh" {
		s.t.Error("wrong credentials")
	}
	for key, entries := range md {
		if key == "cookie" || strings.HasPrefix(key, "x-") || strings.Contains(strings.Join(entries, ","), "secret") {
			s.t.Errorf("unexpected metadata %q", key)
		}
	}
	if deadline, ok := ctx.Deadline(); !ok || time.Until(deadline) > 5100*time.Millisecond {
		s.t.Error("missing deadline")
	}
	return &userv1.GetMeResponse{Id: 42, DisplayName: "Anna"}, nil
}

func TestUsers(t *testing.T) {
	listener := bufconn.Listen(1024 * 1024)
	server := grpc.NewServer()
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
	ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("refresh", "secret", "authorization", "Bearer secret"))
	req := httptest.NewRequestWithContext(auth.WithAccessToken(ctx, "fresh"), "GET", "/api/v1/users/me?extra=1", nil)
	req.Header.Set("Authorization", "Bearer secret")
	req.Header.Set("Cookie", "gostream_session=secret")
	req.Header.Set("X-User-Id", "99")
	req.Header.Set("X-Forwarded-For", "untrusted")
	w := httptest.NewRecorder()
	Users(client)(w, req)
	if w.Code != 200 || strings.TrimSpace(w.Body.String()) != `{"id":42,"displayName":"Anna"}` || w.Header().Get("Set-Cookie") != "" {
		t.Fatal(w.Code, w.Body.String())
	}
}

type failingClient struct{ code codes.Code }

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
		Users(failingClient{code})(w, httptest.NewRequestWithContext(ctx, "GET", "/", nil))
		cancel()
		if w.Code != want || !strings.Contains(w.Body.String(), http.StatusText(want)) || strings.Contains(w.Body.String(), "private") {
			t.Errorf("%v: %d %s", code, w.Code, w.Body.String())
		}
	}
	ctx, cancel := context.WithCancel(auth.WithAccessToken(t.Context(), "fresh"))
	cancel()
	w := httptest.NewRecorder()
	Users(failingClient{codes.DeadlineExceeded})(w, httptest.NewRequestWithContext(ctx, "GET", "/", nil))
	if w.Body.Len() != 0 {
		t.Fatal("response after cancellation")
	}
}
