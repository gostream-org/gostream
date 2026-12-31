package outbox

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/segmentio/kafka-go"
)

type Writer interface {
	WriteMessages(context.Context, ...kafka.Message) error
}
type Publisher struct {
	Pool   *pgxpool.Pool
	Writer Writer
}

// PublishOne holds a row lock until broker acknowledgement and the database update.
// A crash between those steps may redeliver the same event_id.
func (p Publisher) PublishOne(ctx context.Context) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	tx, err := p.Pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(context.Background())
	var id, videoID, topic string
	var payload []byte
	var attempts int
	err = tx.QueryRow(ctx, `SELECT id::text,video_id::text,topic,payload,attempts FROM video_outbox WHERE published_at IS NULL AND next_attempt_at <= now() ORDER BY created_at,id FOR UPDATE SKIP LOCKED LIMIT 1`).Scan(&id, &videoID, &topic, &payload, &attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err = p.Writer.WriteMessages(ctx, kafka.Message{Topic: topic, Key: []byte(videoID), Value: payload}); err != nil {
		if ctx.Err() != nil {
			return true, ctx.Err()
		}
		delay := time.Second * time.Duration(1<<min(attempts, 6))
		_, updateErr := tx.Exec(ctx, `UPDATE video_outbox SET attempts=attempts+1,next_attempt_at=$2 WHERE id=$1`, id, time.Now().Add(delay))
		if updateErr != nil {
			return true, updateErr
		}
		if updateErr = tx.Commit(ctx); updateErr != nil {
			return true, updateErr
		}
		return true, err
	}
	_, err = tx.Exec(ctx, `UPDATE video_outbox SET published_at=now(),attempts=attempts+1 WHERE id=$1`, id)
	if err != nil {
		return true, err
	}
	return true, tx.Commit(ctx)
}

func (p Publisher) Run(ctx context.Context) {
	for ctx.Err() == nil {
		found, err := p.PublishOne(ctx)
		if err != nil && ctx.Err() == nil {
			slog.Warn("outbox publication failed; will retry", "error", err)
		}
		if found && err == nil {
			continue
		}
		timer := time.NewTimer(time.Second)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}
