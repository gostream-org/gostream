# GoStream API Gateway

[Browser API (OpenAPI)](api/openapi.yaml) · [User Service](../user-service/README.md)

Nginx sends /api requests to this Go and Chi service. The browser receives
an HttpOnly, SameSite=Lax cookie. HTTPS adds Secure and the __Host- prefix.
The gateway owns the OIDC callback, PKCE, state and nonce checks, and verifies
the ID token. PostgreSQL stores the SHA-256 session hash and AES-256-GCM
encrypted OAuth credentials bound to that hash. The fixed session lifetime
is 30 minutes. Logout checks Origin and deletes the local session.
Keycloak SSO remains active.

The only protected upstream route is GET /api/v1/users/me. The gateway locks
the session row while reading and refreshing credentials. It forwards the
access token as Bearer metadata on the [GetMe RPC](../contracts/proto/user/v1/user.proto).
The RPC inherits HTTP cancellation and has a five-second deadline. The response
includes a stable public UUID in `id`, `displayName` and `email`. The email is an empty string when
the access token has no email claim.

Use `GET /api/v1/users/me?include=uploads` to include an `uploads` array
of video IDs and titles, newest first. An account with no uploads receives
an empty array. The default response omits the array.

Deploy both services together. A missing public UUID causes HTTP 502.
An unavailable service returns HTTP 503
and a deadline error returns 504. Browser credentials stay in the gateway.
User Service verifies the JWT and returns the profile. GET /api/health checks
the session database. GET /api/hello is the deployment probe.

## Account settings

The profile sends `PATCH /api/v1/users/me` with `{"displayName":"Ania"}`.
The gateway forwards the name and session identity to User Service.
The browser posts an empty form to `/api/auth/email` or `/api/auth/password`
to start a Keycloak action. All three requests require the configured Origin
and an active session. The callback validates the session-bound state, exchanges
the authorization code and redirects to `/profile` with fresh tokens.

Fresh realm imports enable UPDATE_EMAIL and UPDATE_PASSWORD. For an existing
realm, open **Authentication → Required actions** in the Keycloak Admin Console
and enable **Update Email** and **Update Password**. Leave **Default action**
off. Restarting Compose does not update an existing realm. Email is the login
identifier. The development realm does not verify email ownership. Configure
SMTP and email verification before requiring proof of address ownership.

## Run locally

From the repository root, fill in the five local secrets from .env.example.
SESSION_KEY must be 32 random bytes encoded as 64 hex characters. Keep it
stable across restarts. Replacing it invalidates existing sessions.
Use a separate SESSION_DB_PASSWORD. Changing the environment variable alone
does not rotate an existing PostgreSQL password.

```sh
docker compose up -d --build --wait
docker compose logs api-gateway user-service
```

Open http://localhost:3000. Use localhost consistently for the callback and
logout origin. The local Keycloak console runs at http://localhost:8180/admin/.

## Existing realms

Keycloak skips existing realms on import. Before logging in, add the audience
mapper to gostream-backend once. The helper prompts for the master realm
administrator password. Pass the administrator username as its first argument
if it differs from admin. It leaves existing mappers unchanged.

```sh
sh infra/keycloak/add-user-audience.sh
```

For pis07, copy the same script to the VM and run it with sudo from
/opt/gostream-big-env. Alternatively, in the gostream realm select Clients,
gostream-backend, Client scopes, gostream-backend-dedicated, Mappers and
add an Audience mapper. Set Included Custom Audience to user-service and
include it in access tokens only. Sign in again to obtain a new token.
Do not delete the realm or its volume to update a mapper.

## Preview

The deploy agent must receive USER_DB_PASSWORD, SESSION_DB_PASSWORD,
SESSION_KEY and GOSTREAM_CLIENT_SECRET (the value in Keycloak's keycloak.env).
Use separate credentials for preview. The expected issuer is
http://localhost:8088/keycloak/realms/gostream via the SSH tunnel.
OIDC_DIAL_ADDR directs discovery and token exchange to keycloak:8080
inside Docker without changing issuer validation. Set `USER_SERVICE_GRPC_ADDR=user-rpc:50051`.
The alias selects the internal api network. Set `GRPC_TLS_ENABLED=true`
and point `GRPC_TLS_CA_FILE` at the mounted CA certificate. The client
verifies the server name `user-service`. Local Compose explicitly sets
`GRPC_TLS_ENABLED=false`. Run `docker compose exec -T api-gateway /app/server check-grpc`
to check that an anonymous GetMe call reaches the authentication interceptor.

## Tests

Run `go test ./...` and `go vet ./...` in this directory.
TEST_SESSION_DATABASE_URL enables the concurrent refresh and logout test
on a disposable gateway database. For TestKeycloak, use a local test realm
with check@example.com and export TEST_KEYCLOAK_PASSWORD and
GOSTREAM_CLIENT_SECRET. No production credentials are needed.

For the full local browser flow, run Compose with a disposable Keycloak realm,
export `TEST_BROWSER_PASSWORD` for check@example.com and run
`go test ./internal/auth -run '^TestBrowserProfile$' -count=1 -timeout 31m`.
Set `TEST_REFRESH_WAIT` longer than the access token lifetime and shorter
than the 30-minute session to exercise refresh, for example `6m` for a
five-minute access token.
