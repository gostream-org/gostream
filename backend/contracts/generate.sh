#!/bin/sh
set -eu
cd "$(dirname "$0")"
GOBIN=$(mktemp -d)
export GOBIN PATH="$GOBIN:$PATH"
trap 'rm -rf "$GOBIN"' EXIT
go install github.com/bufbuild/buf/cmd/buf@v1.61.0
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.6.1
buf lint
buf generate
