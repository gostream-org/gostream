# Video events

`video.uploaded` is a versioned JSON event. The Kafka record key is `video_id`.

```json
{
  "event_id": "550e8400-e29b-41d4-a716-446655440000",
  "version": 1,
  "occurred_at": "2026-12-30T12:00:00Z",
  "video_id": "550e8400-e29b-41d4-a716-446655440001",
  "bucket": "gostream",
  "video_key": "videos/550e8400-e29b-41d4-a716-446655440001/original"
}
```

The event identifies an uploaded original in MinIO. It contains no file bytes,
JWT or credentials. Consumers use their own MinIO credentials.

Video Service commits the video and its outbox event in one database transaction.
The publisher sends synchronously with broker acknowledgement, then records
`published_at`. Delivery is at least once: a crash after acknowledgement but before
the database update can produce duplicates with the same `event_id`. Future consumers
must make processing idempotent and commit their Kafka offset after completing work.

Version 1 requires the fields above. Additive fields may be introduced; consumers
should ignore unknown fields. Incompatible changes require a new version and an
explicit consumer migration. Broker acknowledgement does not mean the video has
been processed. Media Service and HLS processing are not implemented yet.
