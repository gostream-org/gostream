package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gostream-org/gostream/api-gateway/internal/clients"
	"github.com/gostream-org/gostream/api-gateway/internal/httpapi"
	userv1 "github.com/gostream-org/gostream/contracts/gen/user/v1"
)

type profile struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
}

func Users(users userv1.UserServiceClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		result, err := clients.GetMe(ctx, users)
		if r.Context().Err() == context.Canceled {
			return
		}
		if err != nil {
			httpapi.GRPCError(w, err)
			return
		}
		if result.PublicId == "" {
			httpapi.Error(w, http.StatusBadGateway)
			return
		}
		httpapi.JSON(w, http.StatusOK, profile{ID: result.PublicId, DisplayName: result.DisplayName})
	}
}
