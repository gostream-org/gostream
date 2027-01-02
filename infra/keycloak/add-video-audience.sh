#!/bin/sh
# Run from the repository root or from /opt/gostream-big-env on pis07.
set -eu
docker compose exec keycloak bash -ec '
    set -o pipefail
    umask 077
    dir=$(mktemp -d)
    trap "rm -f -- $dir/config; rmdir $dir" EXIT
    admin() { /opt/keycloak/bin/kcadm.sh "$@" --config "$dir/config"; }
    base="http://localhost:8080${KC_HTTP_RELATIVE_PATH:-}"
    admin config credentials --server "$base" --realm master --user "$1"
    client=$(admin get clients -r gostream -q clientId=gostream-backend --fields id --format csv --noquotes)
    [[ "$client" =~ ^[[:alnum:]-]+$ ]] || exit 1
    endpoint="clients/$client/protocol-mappers/models"
    names=$(admin get "$endpoint" -r gostream --fields name --format csv --noquotes)
    if grep -Fxq "video-service audience" <<< "$names"; then
        echo "Audience mapper already exists. Verify its settings in the Admin Console."
        exit 0
    fi
    admin create "$endpoint" -r gostream -f - <<JSON
{
  "name": "video-service audience",
  "protocol": "openid-connect",
  "protocolMapper": "oidc-audience-mapper",
  "config": {
    "included.custom.audience": "video-service",
    "access.token.claim": "true",
    "id.token.claim": "false"
  }
}
JSON
' bash "${1:-admin}"
