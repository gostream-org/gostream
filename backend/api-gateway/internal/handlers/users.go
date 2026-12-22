package handlers

import (
	"context"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"time"

	"github.com/gostream-org/gostream/api-gateway/internal/clients"
	"github.com/gostream-org/gostream/api-gateway/internal/httpapi"
	userv1 "github.com/gostream-org/gostream/contracts/gen/user/v1"
)

type upload struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

type profile struct {
	ID          string    `json:"id"`
	DisplayName string    `json:"displayName"`
	Email       string    `json:"email"`
	Uploads     *[]upload `json:"uploads,omitempty"`
}

func Users(users userv1.UserServiceClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		if r.Method == http.MethodPatch {
			updateDisplayName(ctx, w, r, users)
			return
		}
		includeUploads := r.URL.Query().Get("include") == "uploads"
		result, err := clients.GetMe(ctx, users, includeUploads)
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
		response := profile{ID: result.PublicId, DisplayName: result.DisplayName, Email: result.Email}
		if includeUploads {
			uploads := make([]upload, len(result.Uploads))
			for i, video := range result.Uploads {
				uploads[i] = upload{ID: video.Id, Title: video.Title}
			}
			response.Uploads = &uploads
		}
		httpapi.JSON(w, http.StatusOK, response)
	}
}

func updateDisplayName(ctx context.Context, w http.ResponseWriter, r *http.Request, users userv1.UserServiceClient) {
	contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || contentType != "application/json" {
		httpapi.Error(w, http.StatusUnsupportedMediaType)
		return
	}
	var body struct {
		DisplayName string `json:"displayName"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&body) != nil || decoder.Decode(new(any)) != io.EOF {
		httpapi.Error(w, http.StatusBadRequest)
		return
	}
	result, err := clients.UpdateDisplayName(ctx, users, body.DisplayName)
	if err != nil {
		httpapi.GRPCError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]string{"displayName": result.DisplayName})
}
