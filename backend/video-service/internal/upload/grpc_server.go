package upload

import (
	"context"
	"io"
	"mime"
	"mime/multipart"
	"strings"
	"time"

	videov1 "github.com/gostream-org/gostream/contracts/gen/video/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type RPCServer struct {
	videov1.UnimplementedVideoServiceServer
	Handler Handler
}

func (s *RPCServer) UploadVideo(stream grpc.ClientStreamingServer[videov1.UploadVideoRequest, videov1.UploadVideoResponse]) error {
	ctx := stream.Context()
	md, _ := metadata.FromIncomingContext(ctx)
	values := md.Get("authorization")
	if len(values) != 1 {
		return status.Error(codes.Unauthenticated, "missing token")
	}
	parts := strings.Fields(values[0])
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return status.Error(codes.Unauthenticated, "invalid token")
	}
	owner, err := s.Handler.Verify(ctx, parts[1])
	if err != nil {
		return status.Error(codes.Unauthenticated, "invalid token")
	}
	first, err := stream.Recv()
	if err != nil {
		return status.Error(codes.InvalidArgument, "missing multipart header")
	}
	typ, params, err := mime.ParseMediaType(first.GetContentType())
	if err != nil || typ != "multipart/form-data" || params["boundary"] == "" {
		return status.Error(codes.InvalidArgument, "invalid multipart header")
	}
	body := &chunkReader{stream: stream}
	form, err := multipart.NewReader(body, params["boundary"]).ReadForm(8 << 20)
	if form != nil {
		defer form.RemoveAll()
	}
	if err != nil {
		if body.err != nil {
			return body.err
		}
		return status.Error(codes.InvalidArgument, "invalid multipart body")
	}
	// Consume through EOF before persisting, enforcing the complete stream limit.
	if _, err = io.Copy(io.Discard, body); err != nil {
		return err
	}
	v, err := s.Handler.Process(ctx, form, owner)
	if err != nil {
		return err
	}
	return stream.SendAndClose(&videov1.UploadVideoResponse{Id: v.ID, Title: v.Title, Description: v.Description, Category: v.Category, Status: v.Status})
}

type chunkReader struct {
	stream  grpc.ClientStreamingServer[videov1.UploadVideoRequest, videov1.UploadVideoResponse]
	pending []byte
	total   int
	err     error
}

func (r *chunkReader) Read(p []byte) (int, error) {
	if len(r.pending) == 0 {
		m, err := r.stream.Recv()
		if err != nil {
			r.err = err
			return 0, err
		}
		chunk, ok := m.Payload.(*videov1.UploadVideoRequest_Chunk)
		if !ok || len(chunk.Chunk) == 0 || len(chunk.Chunk) > 64<<10 {
			r.err = status.Error(codes.InvalidArgument, "expected 1–65536 byte chunk")
			return 0, r.err
		}
		r.total += len(chunk.Chunk)
		if r.total > MaxRequest {
			r.err = status.Error(codes.ResourceExhausted, "upload too large")
			return 0, r.err
		}
		r.pending = chunk.Chunk
	}
	n := copy(p, r.pending)
	r.pending = r.pending[n:]
	return n, nil
}

// Bound stream lifetime even when a caller omits its deadline.
func StreamTimeout(srv any, stream grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	ctx, cancel := context.WithTimeout(stream.Context(), 10*time.Minute)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- handler(srv, &contextStream{ServerStream: stream, ctx: ctx}) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return status.FromContextError(ctx.Err()).Err()
	}
}

type contextStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (s *contextStream) Context() context.Context { return s.ctx }
