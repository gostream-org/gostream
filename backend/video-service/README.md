# Video Service — first upload stage

Local MVP: authenticated upload (HTTP multipart to Gateway, gRPC streaming to Video Service), private MinIO objects and PostgreSQL
metadata with status `UPLOADED`. An outbox publisher sends `video.uploaded` to Kafka.
HLS and FFmpeg processing are not implemented yet.

## Run locally

Add `VIDEO_DB_PASSWORD`, `MINIO_ACCESS_KEY` and `MINIO_SECRET_KEY` to the root
ignored `.env` (see `.env.example`). Use separate random passwords, generated with
`openssl rand -hex 32`. Then run:

```sh
docker compose up -d --build --wait
```

For an existing Keycloak realm, run `sh infra/keycloak/add-video-audience.sh`.
Fresh realms receive the audience mapper automatically. Sign in again afterwards.
This change configures local Compose only; VM deployment is not included.

## Upload

Sign in at http://localhost:3000 and open http://localhost:3000/upload.
Alternatively, use the same browser session in Swagger UI
at http://localhost:3000/swagger/. Alternatively copy your session cookie locally
into a curl cookie file (do not commit it):

```sh
curl -i http://localhost:3000/api/v1/videos \
  -H 'Origin: http://localhost:3000' \
  -b /tmp/gostream-cookies.txt \
  -F 'title=My video' -F 'description=Example' -F 'category=Education' \
  -F 'video=@/path/movie.mp4' -F 'thumbnail=@/path/thumbnail.jpg'
```

Fields: title required (1–200 characters), category required (1–100), description
optional (up to 5000). Exactly one video (MP4/WebM, up to 512 MiB) and one thumbnail
(JPEG/PNG/WebP, up to 5 MiB). Unknown or duplicate fields are rejected. File signatures
are checked; full decoding and media validation require the future processing stage.
The entire request is limited to 518 MiB. Uploads use temporary disk files and a
10-minute timeout; ensure sufficient container temporary disk space.

Success: HTTP 201 with `id`, `title`, `description`, `category`, `status`.
Objects: `videos/<id>/original` and `videos/<id>/thumbnail` in private bucket
`gostream`. MIME types are stored with each object. Inspect them in the MinIO console
at http://localhost:9001 using the configured local credentials. The owner is the
verified Keycloak issuer and subject, never a user-supplied field.

401 = missing/invalid authentication, 403 = wrong/missing browser Origin,
400 = invalid multipart fields/files, 413 = request too large, 503 = storage failure.
Failed object/database writes trigger best-effort object cleanup. Process crashes or
ambiguous database commit failures still require future reconciliation; this is not
an atomic transaction across PostgreSQL and S3. There is no idempotency key yet.

## Checks

```sh
cd backend/video-service
go test ./...
go vet ./...
```

Handler tests use fake storage and verify success, authentication, rejected file
signatures and cleanup on object/database failures. Full integration requires Compose.

## Internal transport

Gateway calls `video.v1.VideoService/UploadVideo` using client-streaming gRPC.
The first message carries the multipart content type and boundary; subsequent
messages contain at most 64 KiB of the multipart body. Video Service parses the
stream with bounded memory and temporary disk spill. JWT travels in gRPC metadata.
There is no HTTP upload endpoint on Video Service; HTTP serves health checks only.
Local Compose binds port 50052 to the internal `video-rpc` interface without TLS.
For deployment configure a Video Service server certificate and the gateway CA;
the expected server name is `video-service`. VM deployment is not included.

## Outbox and Kafka

Set `KAFKA_BROKERS` to a comma-separated broker list. Local Compose uses
`kafka:19092` in the internal events network. The local broker has no host port
and uses plaintext without authentication. Production transport configuration is
not included in this stage. `kafka-init` creates `video.uploaded` if missing.

Every new upload commits its video and event atomically in PostgreSQL. Existing
videos are not backfilled. The publisher runs separately from upload handling,
locks pending rows with `FOR UPDATE SKIP LOCKED`, and marks them published only
after broker acknowledgement. A failed send is retried with exponential backoff
from 1 to 64 seconds. Timeouts roll the transaction back and are retried by the
worker. The upload endpoint and its health check do not depend on Kafka availability.

The event ID stays unchanged across retries. See the [event contract](../contracts/events/README.md)
for duplicate-delivery handling. Published outbox rows are retained; automated
cleanup and backlog monitoring are future work.

Inspect pending tasks:

```sh
docker compose exec video-db psql -U video -d videos \
  -c "SELECT id, video_id, attempts, published_at FROM video_outbox ORDER BY created_at DESC LIMIT 10;"
```

Inspect Kafka events without changing any future Media Service group's offsets:

```sh
docker compose exec kafka /opt/kafka/bin/kafka-console-consumer.sh \
  --bootstrap-server kafka:19092 --topic video.uploaded --from-beginning
```

Integration tests require a disposable PostgreSQL database. They test rollback
when event insertion fails and publication retries with a stable event ID. The
optional Kafka test creates and deletes its own temporary topic.

```sh
TEST_VIDEO_DATABASE_URL=postgres://... go test ./internal/outbox -count=1
TEST_VIDEO_DATABASE_URL=postgres://... TEST_KAFKA_BROKER=kafka:19092 \
  go test ./internal/outbox -count=1
```
