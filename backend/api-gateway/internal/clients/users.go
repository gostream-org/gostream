package clients

import (
	"context"
	"fmt"
	"time"

	"github.com/gostream-org/gostream/api-gateway/internal/auth"
	userv1 "github.com/gostream-org/gostream/contracts/gen/user/v1"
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

func GetMe(ctx context.Context, users userv1.UserServiceClient) (*userv1.GetMeResponse, error) {
	token := auth.AccessToken(ctx)
	if token == "" {
		return nil, status.Error(codes.Unauthenticated, "missing session")
	}
	ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs("authorization", "Bearer "+token))
	return users.GetMe(ctx, &userv1.GetMeRequest{})
}

// Probe verifies the transport and authentication interceptor without a user session.
func Probe(ctx context.Context, users userv1.UserServiceClient) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, err := users.GetMe(ctx, &userv1.GetMeRequest{})
	if status.Code(err) != codes.Unauthenticated {
		return fmt.Errorf("unexpected GetMe probe status %s", status.Code(err))
	}
	return nil
}
