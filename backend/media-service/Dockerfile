FROM golang:1.27.5-alpine AS build
WORKDIR /app/media-service
COPY contracts/go.mod contracts/go.sum /app/contracts/
COPY media-service/go.mod media-service/go.sum ./
RUN go mod download
COPY contracts/events /app/contracts/events
COPY media-service/ ./
RUN CGO_ENABLED=0 go build -mod=readonly -o /app/worker ./cmd/worker
FROM alpine:3.23
RUN apk upgrade --no-cache && apk add --no-cache ca-certificates ffmpeg
WORKDIR /app
COPY --from=build /app/worker ./worker
USER 65532:65532
CMD ["./worker"]
