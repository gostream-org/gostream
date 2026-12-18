.PHONY: run test test-integration generate fmt vet
run:
	go run ./cmd/api
test:
	go test -race ./...
test-integration:
	go test -race -tags=integration ./...
generate:
	docker run --rm -v "$(CURDIR):/src" -w /src sqlc/sqlc:1.30.0 generate
fmt:
	gofmt -w cmd internal db
vet:
	go vet ./...
