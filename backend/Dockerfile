FROM golang:1.27.5-alpine AS build

WORKDIR /app
COPY user-service/go.mod user-service/go.sum ./
RUN go mod download
COPY user-service/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/api

FROM alpine:3.22.8

RUN apk upgrade --no-cache \
    && apk add --no-cache ca-certificates wget
WORKDIR /app
COPY --from=build /app/server ./server
USER 65532:65532
EXPOSE 8080
CMD ["./server"]

