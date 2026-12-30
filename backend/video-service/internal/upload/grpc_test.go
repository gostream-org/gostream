package upload

import (
	"bytes"
	"context"
	videov1 "github.com/gostream-org/gostream/contracts/gen/video/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"mime/multipart"
	"net"
	"testing"
	"time"
)

func TestRPCUpload(t *testing.T) {
	for _, anonymous := range []bool{false, true} {
		t.Run(map[bool]string{false: "authenticated", true: "anonymous"}[anonymous], func(t *testing.T) {
			obj := &objects{}
			saved := false
			srv := grpc.NewServer(grpc.MaxRecvMsgSize(70 << 10))
			videov1.RegisterVideoServiceServer(srv, &RPCServer{Handler: Handler{Bucket: "gostream", Objects: obj, Verify: func(context.Context, string) (Identity, error) { return Identity{"issuer", "subject"}, nil }, Save: func(_ context.Context, v Record) error { saved = true; return nil }}})
			listener := bufconn.Listen(1 << 20)
			go srv.Serve(listener)
			defer srv.Stop()
			conn, err := grpc.NewClient("passthrough:///test", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }))
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			if !anonymous {
				ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer token")
			}
			stream, err := videov1.NewVideoServiceClient(conn).UploadVideo(ctx)
			if err != nil {
				t.Fatal(err)
			}
			var body bytes.Buffer
			form := multipart.NewWriter(&body)
			form.WriteField("title", "Test")
			form.WriteField("category", "Education")
			f, _ := form.CreateFormFile("video", "a.mp4")
			f.Write([]byte{0, 0, 0, 24, 'f', 't', 'y', 'p', 'm', 'p', '4', '2', 0, 0, 0, 0, 'm', 'p', '4', '2', 'i', 's', 'o', 'm'})
			f, _ = form.CreateFormFile("thumbnail", "a.png")
			f.Write([]byte("\x89PNG\r\n\x1a\n"))
			form.Close()
			stream.Send(&videov1.UploadVideoRequest{Payload: &videov1.UploadVideoRequest_ContentType{ContentType: form.FormDataContentType()}})
			// Small chunks exercise boundaries split across messages.
			for body.Len() > 0 {
				b := make([]byte, 17)
				n, _ := body.Read(b)
				if e := stream.Send(&videov1.UploadVideoRequest{Payload: &videov1.UploadVideoRequest_Chunk{Chunk: b[:n]}}); e != nil {
					break
				}
			}
			result, err := stream.CloseAndRecv()
			if anonymous {
				if status.Code(err) != codes.Unauthenticated || saved || obj.puts != 0 {
					t.Fatalf("err=%v saved=%v puts=%d", err, saved, obj.puts)
				}
				return
			}
			if err != nil || !saved || obj.puts != 2 || result.GetStatus() != "UPLOADED" {
				t.Fatalf("result=%v err=%v saved=%v puts=%d", result, err, saved, obj.puts)
			}
		})
	}
}
