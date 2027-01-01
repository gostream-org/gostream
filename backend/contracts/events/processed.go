package events

const VideoProcessedTopic = "video.processed"

type VideoProcessed struct {
	EventID       string `json:"event_id"`
	Version       int    `json:"version"`
	SourceEventID string `json:"source_event_id"`
	VideoID       string `json:"video_id"`
	Status        string `json:"status"`
	Bucket        string `json:"bucket"`
	PlaylistKey   string `json:"playlist_key,omitempty"`
}
