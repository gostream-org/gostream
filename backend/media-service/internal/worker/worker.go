package worker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gostream-org/gostream/contracts/events"
	"github.com/gostream-org/gostream/media-service/internal/database/sqlc"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"
	"github.com/segmentio/kafka-go"
)

type Worker struct {
	Pool    *pgxpool.Pool
	Objects *minio.Client
	Writer  *kafka.Writer
	Bucket  string
}

func Validate(e events.VideoUploaded, bucket string) error {
	if e.Version != 1 || e.Bucket != bucket || e.VideoKey != "videos/"+e.VideoID+"/original" {
		return errors.New("invalid upload event")
	}
	if _, err := uuid.Parse(e.EventID); err != nil {
		return err
	}
	_, err := uuid.Parse(e.VideoID)
	return err
}

// Jobs are locked for the whole processing transaction. Duplicate deliveries reuse
// the committed result a crash before commit causes a deterministic retry.
func (w Worker) Handle(ctx context.Context, data []byte) error {
	var event events.VideoUploaded
	if err := json.Unmarshal(data, &event); err != nil {
		return err
	}
	if err := Validate(event, w.Bucket); err != nil {
		return err
	}
	videoID, err := uuid.Parse(event.VideoID)
	if err != nil {
		return err
	}
	sourceEventID, err := uuid.Parse(event.EventID)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Minute)
	defer cancel()
	tx, err := w.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	queries := sqlc.New(tx)
	if err = queries.EnsureMediaJob(ctx, sqlc.EnsureMediaJobParams{VideoID: videoID, SourceEventID: sourceEventID}); err != nil {
		return err
	}
	job, err := queries.LockMediaJob(ctx, videoID)
	if err != nil {
		return err
	}
	if job.SourceEventID != sourceEventID {
		return errors.New("conflicting upload event")
	}
	result := job.Result
	if len(result) == 0 {
		playlist, err := w.process(ctx, event)
		if err != nil && !errors.Is(err, ErrInvalidMedia) {
			return err
		}
		state := "READY"
		if err != nil {
			state = "FAILED"
			slog.Warn("invalid media", "video_id", event.VideoID)
		}
		id, err := uuid.NewRandom()
		if err != nil {
			return err
		}
		result, err = json.Marshal(events.VideoProcessed{EventID: id.String(), Version: 1, SourceEventID: event.EventID, VideoID: event.VideoID, Status: state, Bucket: event.Bucket, PlaylistKey: playlist})
		if err != nil {
			return err
		}
		if err = queries.CompleteMediaJob(ctx, sqlc.CompleteMediaJobParams{VideoID: videoID, Result: result}); err != nil {
			return err
		}
	}
	// Persist the result before publication on redelivery publish the same event.
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	return w.Writer.WriteMessages(ctx, kafka.Message{Topic: events.VideoProcessedTopic, Key: []byte(event.VideoID), Value: result})
}

var ErrInvalidMedia = errors.New("invalid media")

func Transcode(ctx context.Context, input, output string) error {
	cmd := exec.CommandContext(ctx, "ffmpeg",
		"-nostdin",
		"-hide_banner",
		"-loglevel", "error",

		// Input and stream selection.
		"-protocol_whitelist", "file",
		"-format_whitelist", "mov,matroska,webm",
		"-i", input,
		"-map", "0:v:0",
		"-map", "0:a:0?",

		// Video encoding.
		"-vf", "scale=1280:720:force_original_aspect_ratio=decrease:force_divisible_by=2",
		"-c:v", "libx264",
		"-preset", "veryfast",
		"-crf", "23",
		"-pix_fmt", "yuv420p",
		"-flags", "+cgop",
		"-force_key_frames", "expr:gte(t,n_forced*4)",

		// Audio encoding.
		"-c:a", "aac",
		"-b:a", "128k",

		// HLS playlist and segments.
		"-f", "hls",
		"-hls_time", "4",
		"-hls_playlist_type", "vod",
		"-hls_flags", "independent_segments",
		"-hls_segment_filename", filepath.Join(output, "segment_%05d.ts"),
		filepath.Join(output, "index.m3u8"),
	)
	// Keep FFmpeg output bounded regardless of a malformed input.
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("%w: ffmpeg failed", ErrInvalidMedia)
	}
	return nil
}

func (w Worker) process(ctx context.Context, e events.VideoUploaded) (string, error) {
	dir, err := os.MkdirTemp("", "gostream-media-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	obj, err := w.Objects.GetObject(ctx, e.Bucket, e.VideoKey, minio.GetObjectOptions{})
	if err != nil {
		return "", err
	}
	defer obj.Close()
	input := filepath.Join(dir, "original")
	file, err := os.Create(input)
	if err != nil {
		return "", err
	}
	n, copyErr := io.Copy(file, io.LimitReader(obj, (512<<20)+1))
	closeErr := file.Close()
	if copyErr != nil {
		return "", copyErr
	}
	if closeErr != nil {
		return "", closeErr
	}
	if n == 0 || n > 512<<20 {
		return "", ErrInvalidMedia
	}
	output := filepath.Join(dir, "hls")
	if err = os.Mkdir(output, 0700); err != nil {
		return "", err
	}
	if err = Transcode(ctx, input, output); err != nil {
		return "", err
	}
	prefix := "videos/" + e.VideoID + "/hls/" + e.EventID + "/"
	files, err := os.ReadDir(output)
	if err != nil {
		return "", err
	}
	// Upload all segments before exposing the playlist in the result event.
	for _, entry := range files {
		if !strings.HasSuffix(entry.Name(), ".ts") {
			continue
		}
		if _, err = w.Objects.FPutObject(ctx, e.Bucket, prefix+entry.Name(), filepath.Join(output, entry.Name()), minio.PutObjectOptions{ContentType: "video/mp2t"}); err != nil {
			return "", err
		}
	}
	key := prefix + "index.m3u8"
	_, err = w.Objects.FPutObject(ctx, e.Bucket, key, filepath.Join(output, "index.m3u8"), minio.PutObjectOptions{ContentType: "application/vnd.apple.mpegurl"})
	return key, err
}
