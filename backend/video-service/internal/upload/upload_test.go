package upload

import (
	"bytes"
	"context"
	"errors"
	"github.com/minio/minio-go/v7"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"testing"
)

type objects struct {
	puts, deletes int
	fail          bool
}

func (o *objects) PutObject(_ context.Context, _, _ string, r io.Reader, _ int64, _ minio.PutObjectOptions) (minio.UploadInfo, error) {
	o.puts++
	io.Copy(io.Discard, r)
	if o.fail {
		return minio.UploadInfo{}, errors.New("offline")
	}
	return minio.UploadInfo{}, nil
}
func (o *objects) RemoveObject(context.Context, string, string, minio.RemoveObjectOptions) error {
	o.deletes++
	return nil
}
func TestUpload(t *testing.T) {
	for _, tc := range []struct {
		name                            string
		unauth, bad, dbFail, objectFail bool
		uncertain                       bool
		status, puts, deletes           int
	}{
		{name: "commit acknowledgement lost", uncertain: true, status: 503, puts: 2, deletes: 0},
		{name: "success", status: 201, puts: 2}, {name: "anonymous", unauth: true, status: 401}, {name: "spoofed format", bad: true, status: 400}, {name: "database failure", dbFail: true, status: 503, puts: 2, deletes: 2}, {name: "object failure", objectFail: true, status: 503, puts: 1, deletes: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var body bytes.Buffer
			form := multipart.NewWriter(&body)
			form.WriteField("title", "Test")
			form.WriteField("description", "Description")
			form.WriteField("category", "Education")
			f, _ := form.CreateFormFile("video", "movie.mp4")
			video := []byte{0, 0, 0, 24, 'f', 't', 'y', 'p', 'm', 'p', '4', '2', 0, 0, 0, 0, 'm', 'p', '4', '2', 'i', 's', 'o', 'm'}
			if tc.bad {
				video = []byte("not a video")
			}
			f.Write(video)
			f, _ = form.CreateFormFile("thumbnail", "image.png")
			f.Write([]byte("\x89PNG\r\n\x1a\n"))
			form.Close()
			req := httptest.NewRequest("POST", "/api/v1/videos", &body)
			req.Header.Set("Content-Type", form.FormDataContentType())
			if !tc.unauth {
				req.Header.Set("Authorization", "Bearer test")
			}
			obj := &objects{fail: tc.objectFail}
			saved := false
			h := Handler{Bucket: "gostream", Objects: obj, Verify: func(context.Context, string) (Identity, error) { return Identity{"issuer", "subject"}, nil }, Save: func(_ context.Context, r Record) error {
				if r.Owner.Subject != "subject" || r.Status != "UPLOADED" {
					t.Fatal(r)
				}
				saved = true
				if tc.uncertain {
					return errors.Join(ErrSaveOutcomeUnknown, errors.New("connection lost after commit"))
				}
				if tc.dbFail {
					return errors.New("offline")
				}
				return nil
			}}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			if w.Code != tc.status || obj.puts != tc.puts || obj.deletes != tc.deletes {
				t.Fatalf("status=%d puts=%d deletes=%d body=%s", w.Code, obj.puts, obj.deletes, w.Body)
			}
			if tc.status == 201 && !saved {
				t.Fatal("metadata missing")
			}
		})
	}
}
