# GoStream User Service

[Internal API](api/openapi.yaml) · [Browser API](../api-gateway/api/openapi.yaml)

The Go and Chi service listens on port 8080 inside Docker. It owns profiles.
The gateway handles login, session cookies and refresh. Only the gateway
connects to the session database. Existing profiles remain in the original
database. The historical sessions table is unused and old cookies require
a new sign-in.

GET /api/v1/users/me requires a signed Keycloak access token. The service
checks RS256 using the configured JWKS URL, expiry, issuer, audience
user-service, authorized party gostream-backend, type Bearer and subject.
It looks up the profile by (iss, sub) and creates it on first access.
The service does not receive the OIDC client secret or session encryption key.

## Run and test

Start the stack following the [gateway instructions](../api-gateway/README.md).
For a standalone process set DATABASE_URL, OIDC_ISSUER, OIDC_CLIENT_ID and
OIDC_JWKS_URL. PORT defaults to 8080. Goose applies migrations at startup.

```sh
go test ./...
go vet ./...
docker run --rm -v "$PWD:/src" -w /src sqlc/sqlc:1.30.0 generate
```

Use TEST_DATABASE_URL only with a disposable profile database. The test
runs migrations and rolls back its profile write. Regenerate sqlc after SQL changes.
