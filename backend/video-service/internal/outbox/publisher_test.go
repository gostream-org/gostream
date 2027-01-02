package outbox_test

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/gostream-org/gostream/contracts/events"
	"github.com/gostream-org/gostream/video-service/db"
	"github.com/gostream-org/gostream/video-service/internal/outbox"
	"github.com/gostream-org/gostream/video-service/internal/upload"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/segmentio/kafka-go"
)

type writer struct {
	fail     bool
	messages []kafka.Message
}

func (w *writer) WriteMessages(_ context.Context, messages ...kafka.Message) error {
	w.messages = append(w.messages, messages...)
	if w.fail {
		return errors.New("broker unavailable")
	}
	return nil
}

// Requires a disposable database: this test temporarily rejects all outbox inserts.
func TestTransactionalOutbox(t *testing.T) {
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
	save := upload.Database(pool)
	v := upload.Record{ID: uuid.NewString(), Owner: upload.Identity{Issuer: "test", Subject: "owner"}, Title: "Test", Category: "Education", Bucket: "gostream", VideoKey: "videos/test/original", ThumbnailKey: "videos/test/thumbnail"}
	if _, err = pool.Exec(ctx, `ALTER TABLE video_outbox ADD CONSTRAINT test_reject_event CHECK (false) NOT VALID`); err != nil {
		t.Fatal(err)
	}
	defer func() {
		pool.Exec(context.Background(), `ALTER TABLE video_outbox DROP CONSTRAINT IF EXISTS test_reject_event`)
	}()
	if err = save(ctx, v); err == nil {
		t.Fatal("expected outbox insert failure")
	}
	var count int
	if err = pool.QueryRow(ctx, `SELECT count(*) FROM videos WHERE id=$1`, v.ID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("video persisted without event: count=%d err=%v", count, err)
	}
	if _, err = pool.Exec(ctx, `ALTER TABLE video_outbox DROP CONSTRAINT test_reject_event`); err != nil {
		t.Fatal(err)
	}
	if err = save(ctx, v); err != nil {
		t.Fatal(err)
	}
	var payload []byte
	if err = pool.QueryRow(ctx, `SELECT payload FROM video_outbox WHERE video_id=$1 AND published_at IS NULL`, v.ID).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	var event events.VideoUploaded
	if err = json.Unmarshal(payload, &event); err != nil {
		t.Fatal(err)
	}
	if event.EventID == "" || event.VideoID != v.ID || event.VideoKey != v.VideoKey || event.Bucket != v.Bucket || event.Version != 1 || event.OccurredAt.IsZero() {
		t.Fatalf("invalid event: %+v", event)
	}
	w := &writer{fail: true}
	publisher := outbox.Publisher{Pool: pool, Writer: w}
	if found, e := publisher.PublishOne(ctx); !found || e == nil {
		t.Fatalf("expected retryable failure: found=%v err=%v", found, e)
	}
	var attempts int
	if err = pool.QueryRow(ctx, `SELECT attempts FROM video_outbox WHERE video_id=$1 AND published_at IS NULL AND next_attempt_at>now()`, v.ID).Scan(&attempts); err != nil || attempts != 1 {
		t.Fatalf("retry not recorded: attempts=%d err=%v", attempts, err)
	}
	if found, e := publisher.PublishOne(ctx); found || e != nil {
		t.Fatalf("retry ran before backoff: %v %v", found, e)
	}
	if _, err = pool.Exec(ctx, `UPDATE video_outbox SET next_attempt_at=now() WHERE video_id=$1`, v.ID); err != nil {
		t.Fatal(err)
	}
	w.fail = false
	if found, e := publisher.PublishOne(ctx); !found || e != nil {
		t.Fatalf("publish failed: %v %v", found, e)
	}
	if len(w.messages) != 2 || string(w.messages[0].Value) != string(w.messages[1].Value) || string(w.messages[1].Key) != v.ID || w.messages[1].Topic != events.VideoUploadedTopic {
		t.Fatal("event identity changed during retry")
	}
	if err = pool.QueryRow(ctx, `SELECT count(*) FROM video_outbox WHERE video_id=$1 AND published_at IS NOT NULL AND attempts=2`, v.ID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("publication not recorded: count=%d err=%v", count, err)
	}
	if found, e := publisher.PublishOne(ctx); found || e != nil {
		t.Fatalf("published event sent again: %v %v", found, e)
	}
	if _, err = pool.Exec(ctx, `DELETE FROM video_outbox WHERE video_id=$1`, v.ID); err != nil {
		t.Fatal(err)
	}
	pool.Exec(ctx, `DELETE FROM videos WHERE id=$1`, v.ID)
}

func TestKafkaPublication(t *testing.T) {
	broker, url := os.Getenv("TEST_KAFKA_BROKER"), os.Getenv("TEST_VIDEO_DATABASE_URL")
	if broker == "" || url == "" {
		t.Skip("requires disposable TEST_VIDEO_DATABASE_URL and TEST_KAFKA_BROKER")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	bootstrap, err := kafka.DialContext(ctx, "tcp", broker)
	if err != nil {
		t.Fatal(err)
	}
	defer bootstrap.Close()
	controller, err := bootstrap.Controller()
	if err != nil {
		t.Fatal(err)
	}
	admin, err := kafka.DialContext(ctx, "tcp", net.JoinHostPort(controller.Host, strconv.Itoa(controller.Port)))
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	topic := "outbox-test-" + uuid.NewString()
	if err = admin.CreateTopics(kafka.TopicConfig{Topic: topic, NumPartitions: 1, ReplicationFactor: 1}); err != nil {
		t.Fatal(err)
	}
	defer admin.DeleteTopics(topic)
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err = db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	v := upload.Record{ID: uuid.NewString(), Owner: upload.Identity{Issuer: "test", Subject: "owner"}, Title: "Kafka integration", Category: "Education", Bucket: "test", VideoKey: "test/original", ThumbnailKey: "test/thumbnail"}
	if err = upload.Database(pool)(ctx, v); err != nil {
		t.Fatal(err)
	}
	defer func() {
		pool.Exec(context.Background(), `DELETE FROM video_outbox WHERE video_id=$1`, v.ID)
		pool.Exec(context.Background(), `DELETE FROM videos WHERE id=$1`, v.ID)
	}()
	if _, err = pool.Exec(ctx, `UPDATE video_outbox SET topic=$2 WHERE video_id=$1`, v.ID, topic); err != nil {
		t.Fatal(err)
	}
	w := &kafka.Writer{Addr: kafka.TCP(broker), RequiredAcks: kafka.RequireAll}
	defer w.Close()
	if found, e := (outbox.Publisher{Pool: pool, Writer: w}).PublishOne(ctx); !found || e != nil {
		t.Fatalf("publication failed: %v %v", found, e)
	}
	r := kafka.NewReader(kafka.ReaderConfig{Brokers: []string{broker}, Topic: topic, Partition: 0, MinBytes: 1, MaxBytes: 1 << 20})
	defer r.Close()
	message, err := r.ReadMessage(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var event events.VideoUploaded
	if err = json.Unmarshal(message.Value, &event); err != nil {
		t.Fatal(err)
	}
	if event.VideoID != v.ID || string(message.Key) != v.ID || event.Version != 1 {
		t.Fatalf("unexpected broker message: %+v", event)
	}
}
