package processed

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/gostream-org/gostream/contracts/events"
	"github.com/gostream-org/gostream/video-service/db"
	"github.com/gostream-org/gostream/video-service/internal/upload"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Requires a disposable database; temporarily rejects READY updates.
func TestApplyTransaction(t *testing.T) {
	url := os.Getenv("TEST_VIDEO_DATABASE_URL")
	if url == "" {
		t.Skip("requires disposable TEST_VIDEO_DATABASE_URL")
	}
	ctx := t.Context()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err = db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	id := uuid.NewString()
	v := upload.Record{ID: id, Owner: upload.Identity{Issuer: "test", Subject: "owner"}, Title: "Processing test", Category: "Test", Bucket: "test", VideoKey: "videos/" + id + "/original", ThumbnailKey: "videos/" + id + "/thumbnail"}
	if err = upload.Database(pool)(ctx, v); err != nil {
		t.Fatal(err)
	}
	defer func() {
		pool.Exec(context.Background(), `DELETE FROM processed_events WHERE video_id=$1`, id)
		pool.Exec(context.Background(), `DELETE FROM video_outbox WHERE video_id=$1`, id)
		pool.Exec(context.Background(), `DELETE FROM videos WHERE id=$1`, id)
	}()
	var source string
	if err = pool.QueryRow(ctx, `SELECT id::text FROM video_outbox WHERE video_id=$1`, id).Scan(&source); err != nil {
		t.Fatal(err)
	}
	e := events.VideoProcessed{EventID: uuid.NewString(), Version: 1, SourceEventID: source, VideoID: id, Status: "READY", Bucket: "test", PlaylistKey: "videos/" + id + "/hls/" + source + "/index.m3u8"}
	payload, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = pool.Exec(ctx, `ALTER TABLE videos ADD CONSTRAINT test_reject_ready CHECK(status <> 'READY') NOT VALID`); err != nil {
		t.Fatal(err)
	}
	defer pool.Exec(context.Background(), `ALTER TABLE videos DROP CONSTRAINT IF EXISTS test_reject_ready`)
	if err = Apply(ctx, pool, payload); err == nil {
		t.Fatal("expected status update failure")
	}
	var count int
	if err = pool.QueryRow(ctx, `SELECT count(*) FROM processed_events WHERE video_id=$1`, id).Scan(&count); err != nil || count != 0 {
		t.Fatalf("event persisted despite failed update: %d %v", count, err)
	}
	if _, err = pool.Exec(ctx, `ALTER TABLE videos DROP CONSTRAINT test_reject_ready`); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err = Apply(ctx, pool, payload); err != nil {
			t.Fatal(err)
		}
	}
	var state, playlist string
	if err = pool.QueryRow(ctx, `SELECT status,playlist_key FROM videos WHERE id=$1`, id).Scan(&state, &playlist); err != nil || state != "READY" || playlist != e.PlaylistKey {
		t.Fatalf("unexpected result: %s %s %v", state, playlist, err)
	}
	if err = pool.QueryRow(ctx, `SELECT count(*) FROM processed_events WHERE video_id=$1`, id).Scan(&count); err != nil || count != 1 {
		t.Fatalf("duplicate not ignored: %d %v", count, err)
	}
	e.EventID = uuid.NewString()
	e.SourceEventID = uuid.NewString()
	e.PlaylistKey = "videos/" + id + "/hls/" + e.SourceEventID + "/index.m3u8"
	payload, _ = json.Marshal(e)
	if err = Apply(ctx, pool, payload); err == nil {
		t.Fatal("unrelated source accepted")
	}
}
