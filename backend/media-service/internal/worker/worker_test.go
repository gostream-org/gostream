package worker

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/gostream-org/gostream/contracts/events"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/segmentio/kafka-go"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestValidate(t *testing.T) {
	id, video := uuid.NewString(), uuid.NewString()
	e := events.VideoUploaded{EventID: id, VideoID: video, Version: 1, Bucket: "test", VideoKey: "videos/" + video + "/original"}
	if Validate(e, "test") != nil {
		t.Fatal("valid event rejected")
	}
	e.VideoKey = "../../etc/passwd"
	if Validate(e, "test") == nil {
		t.Fatal("invalid key accepted")
	}
}
func TestTranscode(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("requires ffmpeg")
	}
	dir := t.TempDir()
	input := filepath.Join(dir, "input.mp4")
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	if err := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-loglevel", "error", "-f", "lavfi", "-i", "color=c=blue:s=320x180:r=25", "-t", "1", "-c:v", "libx264", "-pix_fmt", "yuv420p", input).Run(); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")
	os.Mkdir(out, 0700)
	if err := Transcode(ctx, input, out); err != nil {
		t.Fatal(err)
	}
	playlist, err := os.ReadFile(filepath.Join(out, "index.m3u8"))
	if err != nil || !strings.Contains(string(playlist), "#EXT-X-ENDLIST") {
		t.Fatal(string(playlist), err)
	}
	if _, err = os.Stat(filepath.Join(out, "segment_00000.ts")); err != nil {
		t.Fatal(err)
	}
}

// Opt-in local pipeline test; leaves labeled test videos for manual inspection.
func TestPipeline(t *testing.T) {
	if os.Getenv("TEST_MEDIA_PIPELINE") != "true" {
		t.Skip("requires running local stack")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	cfg, err := pgxpool.ParseConfig("postgres://video@video-db:5432/videos?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.Password = os.Getenv("TEST_VIDEO_PASSWORD")
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	mediaPool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer mediaPool.Close()
	writer := &kafka.Writer{Addr: kafka.TCP(strings.Split(os.Getenv("KAFKA_BROKERS"), ",")...), RequiredAcks: kafka.RequireAll}
	defer writer.Close()
	objects, err := minio.New(os.Getenv("MINIO_ENDPOINT"), &minio.Options{Creds: credentials.NewStaticV4(os.Getenv("MINIO_ACCESS_KEY"), os.Getenv("MINIO_SECRET_KEY"), "")})
	if err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []bool{false, true} {
		id, eventID := uuid.NewString(), uuid.NewString()
		bucket := os.Getenv("MINIO_BUCKET")
		key := "videos/" + id + "/original"
		file := "/fixtures/test.mp4"
		if invalid {
			file = filepath.Join(t.TempDir(), "broken.mp4")
			os.WriteFile(file, []byte("invalid media"), 0600)
		}
		if _, err = objects.FPutObject(ctx, bucket, key, file, minio.PutObjectOptions{ContentType: "video/mp4"}); err != nil {
			t.Fatal(err)
		}
		e := events.VideoUploaded{EventID: eventID, Version: 1, OccurredAt: time.Now().UTC(), VideoID: id, Bucket: bucket, VideoKey: key}
		payload, _ := json.Marshal(e)
		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		_, err = tx.Exec(ctx, `INSERT INTO videos(id,owner_issuer,owner_subject,title,description,category,bucket,video_key,thumbnail_key) VALUES($1,'integration','integration','HLS integration test','','Test',$2,$3,'')`, id, bucket, key)
		if err != nil {
			tx.Rollback(ctx)
			t.Fatal(err)
		}
		_, err = tx.Exec(ctx, `INSERT INTO video_outbox(id,video_id,topic,payload) VALUES($1,$2,$3,$4)`, eventID, id, events.VideoUploadedTopic, payload)
		if err != nil {
			tx.Rollback(ctx)
			t.Fatal(err)
		}
		if err = tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
		expected := "READY"
		if invalid {
			expected = "FAILED"
		}
		for {
			var state string
			var playlist *string
			if err = pool.QueryRow(ctx, `SELECT status,playlist_key FROM videos WHERE id=$1`, id).Scan(&state, &playlist); err != nil {
				t.Fatal(err)
			}
			if state == expected {
				if !invalid {
					if playlist == nil {
						t.Fatal("missing playlist")
					}
					o, e := objects.GetObject(ctx, bucket, *playlist, minio.GetObjectOptions{})
					if e != nil {
						t.Fatal(e)
					}
					info, e := o.Stat()
					o.Close()
					if e != nil || info.Size == 0 {
						t.Fatal("playlist unavailable", e)
					}
				}
				t.Logf("video %s: %s", id, state)
				break
			}
			select {
			case <-ctx.Done():
				t.Fatalf("pipeline timed out: %s", state)
			case <-time.After(time.Second):
			}
		}
		var before, after []byte
		if err = mediaPool.QueryRow(ctx, `SELECT result FROM media_jobs WHERE video_id=$1`, id).Scan(&before); err != nil {
			t.Fatal(err)
		}
		if err = (Worker{Pool: mediaPool, Objects: objects, Writer: writer, Bucket: bucket}).Handle(ctx, payload); err != nil {
			t.Fatal(err)
		}
		if err = mediaPool.QueryRow(ctx, `SELECT result FROM media_jobs WHERE video_id=$1`, id).Scan(&after); err != nil {
			t.Fatal(err)
		}
		if string(before) != string(after) {
			t.Fatal("duplicate task changed its completed result")
		}
	}
}
