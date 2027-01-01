#!/bin/sh
# Bootstrap a fresh checkout and resolve transitive dependencies for each Go module.
set -eu
cd "$(dirname "$0")"
sh contracts/generate.sh
for module in contracts api-gateway user-service video-service media-service; do
    (cd "$module" && go mod tidy)
done
