# GoStream User Service

[Internal API](../contracts/proto/user/v1/user.proto) · [HTTP probes](api/openapi.yaml) · [Browser API](../api-gateway/api/openapi.yaml)

The service listens on gRPC port 50051 and HTTP port 8080 inside Docker. It owns profiles.
The gateway handles login, session cookies and refresh. Only the gateway
connects to the session database. Existing profiles remain in the original
database. The historical sessions table is unused and old cookies require
a new sign-in.

The unary RPC `user.v1.UserService/GetMe` requires a signed Keycloak access token. The service
checks RS256 using the configured JWKS URL, expiry, issuer, audience
user-service, authorized party gostream-backend, type Bearer and subject.
It looks up the profile by (iss, sub) and creates it on first access.
PostgreSQL generates a unique UUID v4 for each profile, including existing
rows during migration. GetMe returns it as `public_id`. The numeric primary
key stays in the database for internal joins and foreign keys.
The service does not receive the OIDC client secret or session encryption key.

The response takes the email from the verified access token. When
`include_uploads` is true, the service uses the resolved profile ID to
query the `uploads` table created by migration `005_uploads.sql`. It returns
only that owner's video IDs and titles, ordered by creation time and then
ID, both descending. This read path does not create uploads or store media.

`UpdateDisplayName` changes the local profile name for the verified issuer and
subject. It accepts 1–60 characters after trimming and rejects control characters.
Later logins preserve the display name. Email and password changes go through
Keycloak and never update this table.

## Run and test

Start the stack following the [gateway instructions](../api-gateway/README.md).
For a standalone process set DATABASE_URL, OIDC_ISSUER, OIDC_CLIENT_ID and
OIDC_JWKS_URL. Goose applies migrations at startup.

`HTTP_PORT` defaults to 8080 for GET /api/health and GET /api/hello.
`GRPC_PORT` defaults to 50051. Compose uses `GRPC_BIND_HOST=user-rpc`
to bind only to the interface on the internal api network. For standalone
development use `GRPC_BIND_HOST=127.0.0.1` and `GRPC_TLS_ENABLED=false`.
Preview requires `GRPC_TLS_ENABLED=true`, `GRPC_TLS_CERT_FILE` and
`GRPC_TLS_KEY_FILE`. The client must send one authorization metadata value
with the Bearer scheme. No browser cookie or profile ID is accepted as proof
of identity.

```sh
go test ./...
go vet ./...
docker run --rm -v "$PWD:/src" -w /src sqlc/sqlc:1.30.0 generate
```

Use TEST_DATABASE_URL only with a disposable profile database. The test
runs migrations and rolls back its profile write. Regenerate sqlc after SQL changes.
