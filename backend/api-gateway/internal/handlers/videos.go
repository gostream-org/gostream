package handlers

import (
	"context"
	"errors"
	"io"
	"mime"
	"net/http"
	"time"

	"github.com/gostream-org/gostream/api-gateway/internal/auth"
	"github.com/gostream-org/gostream/api-gateway/internal/httpapi"
	videov1 "github.com/gostream-org/gostream/contracts/gen/video/v1"
	"github.com/gostream-org/gostream/contracts/requestlog"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func Videos(client videov1.VideoServiceClient, origin string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") != origin {
			httpapi.Error(w, http.StatusForbidden)
			return
		}
		typ, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || typ != "multipart/form-data" || params["boundary"] == "" {
			httpapi.Error(w, http.StatusBadRequest)
			return
		}
		deadline := time.Now().Add(10 * time.Minute)
		_ = http.NewResponseController(w).SetReadDeadline(deadline)
		_ = http.NewResponseController(w).SetWriteDeadline(deadline)
		ctx, cancel := context.WithDeadline(r.Context(), deadline)
		defer cancel()
		ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs(
			"authorization", "Bearer "+auth.AccessToken(ctx),
			requestlog.MetadataKey, requestlog.OutgoingID(ctx),
		))
		stream, err := client.UploadVideo(ctx)
		if err != nil {
			videoError(w, err)
			return
		}
		err = stream.Send(&videov1.UploadVideoRequest{Payload: &videov1.UploadVideoRequest_ContentType{ContentType: r.Header.Get("Content-Type")}})
		if err != nil {
			_, recvErr := stream.CloseAndRecv()
			if recvErr != nil {
				err = recvErr
			}
			videoError(w, err)
			return
		}
		body := http.MaxBytesReader(w, r.Body, 518<<20)
		defer body.Close()
		buffer := make([]byte, 64<<10)
		for {
			n, readErr := body.Read(buffer)
			if n > 0 {
				if err = stream.Send(&videov1.UploadVideoRequest{Payload: &videov1.UploadVideoRequest_Chunk{Chunk: buffer[:n]}}); err != nil {
					_, recvErr := stream.CloseAndRecv()
					if recvErr != nil {
						err = recvErr
					}
					videoError(w, err)
					return
				}
			}
			if readErr == io.EOF {
				break
			}
			if readErr != nil {
				var limit *http.MaxBytesError
				if errors.As(readErr, &limit) {
					httpapi.Error(w, 413)
				} else {
					httpapi.Error(w, 400)
				}
				return
			}
		}
		result, err := stream.CloseAndRecv()
		if err != nil {
			videoError(w, err)
			return
		}
		httpapi.JSON(w, http.StatusCreated, map[string]string{
			"id": result.Id, "title": result.Title, "description": result.Description,
			"category": result.Category, "status": result.Status,
		})
	}
}

func videoError(w http.ResponseWriter, err error) {
	if status.Code(err) == codes.ResourceExhausted {
		httpapi.Error(w, http.StatusRequestEntityTooLarge)
		return
	}
	httpapi.GRPCError(w, err)
}
