package clients

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/gostream-org/gostream/api-gateway/internal/auth"
	userv1 "github.com/gostream-org/gostream/contracts/gen/user/v1"
	"github.com/gostream-org/gostream/contracts/requestlog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func Connect(addr, caFile string) (*grpc.ClientConn, error) {
	var creds credentials.TransportCredentials = insecure.NewCredentials()
	if caFile != "" {
		// Compose resolves the api-only alias user-rpc. The certificate identifies the service.
		tlsCreds, err := credentials.NewClientTLSFromFile(caFile, "user-service")
		if err != nil {
			return nil, err
		}
		creds = tlsCreds
	}
	return grpc.NewClient(addr, grpc.WithTransportCredentials(creds), grpc.WithNoProxy())
}

func userContext(ctx context.Context) (context.Context, error) {
	token := auth.AccessToken(ctx)
	if token == "" {
		return nil, status.Error(codes.Unauthenticated, "missing session")
	}
	id := requestlog.OutgoingID(ctx)
	return metadata.NewOutgoingContext(ctx, metadata.Pairs("authorization", "Bearer "+token, requestlog.MetadataKey, id)), nil
}

func UpdateDisplayName(ctx context.Context, users userv1.UserServiceClient, name string) (*userv1.UpdateDisplayNameResponse, error) {
	ctx, err := userContext(ctx)
	if err != nil {
		return nil, err
	}
	return users.UpdateDisplayName(ctx, &userv1.UpdateDisplayNameRequest{DisplayName: name})
}

func GetMe(ctx context.Context, users userv1.UserServiceClient, includeUploads bool) (*userv1.GetMeResponse, error) {
	id := requestlog.OutgoingID(ctx)
	ctx, err := userContext(ctx)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	result, err := users.GetMe(ctx, &userv1.GetMeRequest{IncludeUploads: includeUploads})
	if err != nil && ctx.Err() != context.Canceled {
		code := status.Code(err)
		slog.Log(ctx, requestlog.GRPCLevel(code), "grpc call failed",
			"request_id", id, "protocol", "grpc", "method", userv1.UserService_GetMe_FullMethodName,
			"status", code.String(), "upstream", "user-service", "duration_ms", time.Since(start).Seconds()*1000)
	}
	return result, err
}

// Probe verifies the transport and authentication interceptor without a user session.
func Probe(ctx context.Context, users userv1.UserServiceClient) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs(requestlog.MetadataKey, requestlog.OutgoingID(ctx)))
	_, err := users.GetMe(ctx, &userv1.GetMeRequest{})
	if status.Code(err) != codes.Unauthenticated {
		return fmt.Errorf("unexpected GetMe probe status %s", status.Code(err))
	}
	return nil
}
