package processed

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gostream-org/gostream/contracts/events"
	"github.com/gostream-org/gostream/video-service/internal/database/sqlc"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/segmentio/kafka-go"
)

func Apply(ctx context.Context, pool *pgxpool.Pool, data []byte) error {
	var e events.VideoProcessed
	if err := json.Unmarshal(data, &e); err != nil {
		return err
	}
	if e.Version != 1 || (e.Status != "READY" && e.Status != "FAILED") {
		return errors.New("invalid processing result")
	}
	var ids [3]uuid.UUID
	for i, id := range []string{e.EventID, e.SourceEventID, e.VideoID} {
		parsed, err := uuid.Parse(id)
		if err != nil {
			return err
		}
		ids[i] = parsed
	}
	eventID, sourceEventID, videoID := ids[0], ids[1], ids[2]
	expected := "videos/" + e.VideoID + "/hls/" + e.SourceEventID + "/index.m3u8"
	if (e.Status == "READY" && e.PlaylistKey != expected) || (e.Status == "FAILED" && e.PlaylistKey != "") {
		return errors.New("invalid playlist key")
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	queries := sqlc.New(tx)
	matches, err := queries.UploadEventMatches(ctx, sqlc.UploadEventMatchesParams{
		VideoID: videoID, Bucket: e.Bucket, SourceEventID: sourceEventID,
	})
	if err != nil {
		return err
	}
	if !matches {
		return errors.New("processing source does not match upload")
	}
	inserted, err := queries.RecordProcessedEvent(ctx, sqlc.RecordProcessedEventParams{
		EventID: eventID, VideoID: videoID,
	})
	if err != nil {
		return err
	}
	if inserted > 0 {
		err = queries.CompleteVideoProcessing(ctx, sqlc.CompleteVideoProcessingParams{
			VideoID: videoID, Status: e.Status, PlaylistKey: e.PlaylistKey,
		})
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
func Run(ctx context.Context, pool *pgxpool.Pool, brokers []string) {
	reader := kafka.NewReader(kafka.ReaderConfig{Brokers: brokers, Topic: events.VideoProcessedTopic, GroupID: "video-service-results", MinBytes: 1, MaxBytes: 1 << 20})
	defer reader.Close()
	for ctx.Err() == nil {
		m, err := reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() == nil {
				slog.Warn("result fetch failed", "error", err)
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Second):
			}
			continue
		}
		for ctx.Err() == nil {
			err = Apply(ctx, pool, m.Value)
			if err == nil {
				err = reader.CommitMessages(ctx, m)
			}
			if err == nil {
				break
			}
			slog.Warn("result handling failed; retrying", "error", err, "topic", strings.TrimSpace(m.Topic))
			select {
			case <-ctx.Done():
				return
			case <-time.After(5 * time.Second):
			}
		}
	}
}
