FROM golang:1.27.5-alpine AS build

WORKDIR /app/video-service
COPY contracts/go.mod contracts/go.sum /app/contracts/
COPY video-service/go.mod video-service/go.sum ./
RUN go mod download
COPY contracts/gen /app/contracts/gen
COPY contracts/requestlog /app/contracts/requestlog
COPY contracts/authjwt /app/contracts/authjwt
COPY contracts/events /app/contracts/events
COPY video-service/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -mod=readonly -o /app/server ./cmd/api

FROM alpine:3.22.8

RUN apk upgrade --no-cache \
    && apk add --no-cache ca-certificates wget
WORKDIR /app
COPY --from=build /app/server ./server
USER 65532:65532
EXPOSE 8080
CMD ["./server"]
