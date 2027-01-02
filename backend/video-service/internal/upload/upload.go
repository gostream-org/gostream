package upload

import (
	"context"
	"encoding/json"
	"errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/gostream-org/gostream/contracts/events"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"
)

const MaxVideo = 512 << 20
const MaxThumbnail = 5 << 20
const MaxRequest = MaxVideo + MaxThumbnail + (1 << 20)

type Identity struct{ Issuer, Subject string }
type Verify func(context.Context, string) (Identity, error)
type Save func(context.Context, Record) error

// ErrSaveOutcomeUnknown means the database may have committed the upload.
// Keep its objects until the outcome can be reconciled; deleting may lose data.
var ErrSaveOutcomeUnknown = errors.New("upload commit outcome unknown")

type Objects interface {
	PutObject(context.Context, string, string, io.Reader, int64, minio.PutObjectOptions) (minio.UploadInfo, error)
	RemoveObject(context.Context, string, string, minio.RemoveObjectOptions) error
}
type Record struct {
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	Description  string   `json:"description"`
	Category     string   `json:"category"`
	Status       string   `json:"status"`
	Owner        Identity `json:"-"`
	Bucket       string   `json:"-"`
	VideoKey     string   `json:"-"`
	ThumbnailKey string   `json:"-"`
}
type Handler struct {
	Verify  Verify
	Save    Save
	Objects Objects
	Bucket  string
}

func Database(pool *pgxpool.Pool) Save {
	return func(ctx context.Context, v Record) error {
		eventID, err := uuid.NewRandom()
		if err != nil {
			return err
		}
		payload, err := json.Marshal(events.VideoUploaded{
			EventID: eventID.String(), Version: 1, OccurredAt: time.Now().UTC(),
			VideoID: v.ID, Bucket: v.Bucket, VideoKey: v.VideoKey,
		})
		if err != nil {
			return err
		}
		tx, err := pool.Begin(ctx)
		if err != nil {
			return err
		}
		defer tx.Rollback(context.Background())
		_, err = tx.Exec(ctx, `INSERT INTO videos (id,owner_issuer,owner_subject,title,description,category,bucket,video_key,thumbnail_key) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`, v.ID, v.Owner.Issuer, v.Owner.Subject, v.Title, v.Description, v.Category, v.Bucket, v.VideoKey, v.ThumbnailKey)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO video_outbox (id,video_id,topic,payload) VALUES ($1,$2,$3,$4)`, eventID.String(), v.ID, events.VideoUploadedTopic, payload)
		if err != nil {
			return err
		}
		return commitUpload(ctx, tx)
	}
}

func commitUpload(ctx context.Context, tx pgx.Tx) error {
	err := tx.Commit(ctx)
	if err == nil || errors.Is(err, pgx.ErrTxCommitRollback) {
		return err
	}
	return errors.Join(ErrSaveOutcomeUnknown, err)
}
func fail(w http.ResponseWriter, code int) { http.Error(w, http.StatusText(code), code) }
func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	headers := r.Header.Values("Authorization")
	if len(headers) != 1 {
		fail(w, 401)
		return
	}
	parts := strings.Fields(headers[0])
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		fail(w, 401)
		return
	}
	owner, err := h.Verify(r.Context(), parts[1])
	if err != nil {
		fail(w, 401)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, MaxRequest)
	err = r.ParseMultipartForm(8 << 20)
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	if err != nil {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			fail(w, 413)
		} else {
			fail(w, 400)
		}
		return
	}
	v, err := h.Process(r.Context(), r.MultipartForm, owner)
	if err != nil {
		code := 500
		switch status.Code(err) {
		case codes.InvalidArgument:
			code = 400
		case codes.Unavailable:
			code = 503
		}
		fail(w, code)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	json.NewEncoder(w).Encode(v)
}

func (h Handler) Process(ctx context.Context, form *multipart.Form, owner Identity) (Record, error) {
	for key, values := range form.Value {
		if (key != "title" && key != "description" && key != "category") || len(values) != 1 {
			return Record{}, uploadError(400)
		}
	}
	for key, files := range form.File {
		if (key != "video" && key != "thumbnail") || len(files) != 1 {
			return Record{}, uploadError(400)
		}
	}
	v := Record{Title: strings.TrimSpace(value(form, "title")), Description: strings.TrimSpace(value(form, "description")), Category: strings.TrimSpace(value(form, "category")), Owner: owner, Bucket: h.Bucket, Status: "UPLOADED"}
	if !validText(v.Title, 200, true) || !validText(v.Description, 5000, false) || !validText(v.Category, 100, true) {
		return Record{}, uploadError(400)
	}
	video, vt, err := file(form, "video", MaxVideo, true)
	if err != nil {
		return Record{}, uploadError(400)
	}
	defer video.Close()
	thumb, tt, err := file(form, "thumbnail", MaxThumbnail, false)
	if err != nil {
		return Record{}, uploadError(400)
	}
	defer thumb.Close()
	id, err := uuid.NewRandom()
	if err != nil {
		return Record{}, uploadError(500)
	}
	v.ID = id.String()
	v.VideoKey = "videos/" + v.ID + "/original"
	v.ThumbnailKey = "videos/" + v.ID + "/thumbnail"
	// Compensate failed writes using a context independent of a disconnected client.
	cleanup := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		for _, key := range []string{v.VideoKey, v.ThumbnailKey} {
			if e := h.Objects.RemoveObject(ctx, v.Bucket, key, minio.RemoveObjectOptions{}); e != nil {
				slog.Error("upload cleanup failed", "video_id", v.ID, "error", e)
			}
		}
	}
	for _, obj := range []struct {
		key, typ string
		f        multipart.File
		size     int64
	}{{v.VideoKey, vt, video, form.File["video"][0].Size}, {v.ThumbnailKey, tt, thumb, form.File["thumbnail"][0].Size}} {
		if _, err = h.Objects.PutObject(ctx, v.Bucket, obj.key, obj.f, obj.size, minio.PutObjectOptions{ContentType: obj.typ}); err != nil {
			cleanup()
			slog.Error("object upload failed", "error", err)
			return Record{}, uploadError(503)
		}
	}
	if err = h.Save(ctx, v); err != nil {
		if errors.Is(err, ErrSaveOutcomeUnknown) {
			slog.Warn("upload commit unconfirmed; objects retained for reconciliation", "video_id", v.ID, "error", err)
		} else {
			cleanup()
		}
		slog.Error("video insert failed", "video_id", v.ID, "error", err)
		return Record{}, uploadError(503)
	}
	return v, nil
}
func value(form *multipart.Form, key string) string {
	if len(form.Value[key]) == 1 {
		return form.Value[key][0]
	}
	return ""
}
func uploadError(code int) error {
	if code == 400 {
		return status.Error(codes.InvalidArgument, "invalid upload")
	}
	if code == 503 {
		return status.Error(codes.Unavailable, "storage unavailable")
	}
	return status.Error(codes.Internal, "upload failed")
}

func validText(s string, max int, required bool) bool {
	return utf8.ValidString(s) && !strings.ContainsRune(s, 0) && utf8.RuneCountInString(s) <= max && (!required || s != "")
}
func file(form *multipart.Form, name string, max int64, video bool) (multipart.File, string, error) {
	files := form.File[name]
	if len(files) != 1 || files[0].Size <= 0 || files[0].Size > max {
		return nil, "", errors.New("invalid size or count")
	}
	f, err := files[0].Open()
	if err != nil {
		return nil, "", err
	}
	b := make([]byte, 512)
	n, err := f.Read(b)
	if err != nil && err != io.EOF {
		f.Close()
		return nil, "", err
	}
	typ := http.DetectContentType(b[:n])
	allowed := typ == "image/jpeg" || typ == "image/png" || typ == "image/webp"
	if video {
		allowed = typ == "video/mp4" || typ == "video/webm"
	}
	if !allowed {
		f.Close()
		return nil, "", errors.New("unsupported format")
	}
	if _, err = f.Seek(0, 0); err != nil {
		f.Close()
		return nil, "", err
	}
	return f, typ, nil
}
