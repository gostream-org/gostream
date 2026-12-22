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
access token as Bearer, discarding browser credentials and identity headers.
User Service verifies the JWT and returns the profile. GET /api/health checks
the session database. GET /api/hello is the deployment probe.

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
inside Docker without changing issuer validation. USER_SERVICE_URL is the
fixed upstream origin. The browser never supplies the destination.

## Tests

Run `go test ./...` and `go vet ./...` in this directory.
TEST_SESSION_DATABASE_URL enables the concurrent refresh and logout test
on a disposable gateway database. For TestKeycloak, use a local test realm
with check@example.com and export TEST_KEYCLOAK_PASSWORD and
GOSTREAM_CLIENT_SECRET. No production credentials are needed.
