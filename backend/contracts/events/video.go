// Package events contains versioned JSON contracts for asynchronous work.
package events

import "time"

const VideoUploadedTopic = "video.uploaded"

type VideoUploaded struct {
	EventID    string    `json:"event_id"`
	Version    int       `json:"version"`
	OccurredAt time.Time `json:"occurred_at"`
	VideoID    string    `json:"video_id"`
	Bucket     string    `json:"bucket"`
	VideoKey   string    `json:"video_key"`
}
