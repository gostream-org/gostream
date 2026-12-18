# GoStream user-service

An independent Go microservice in `backend/user-service/`, named `user` in its
Compose configuration. It owns account registration, authentication and sessions.
HTTP routing uses Chi v5, including route groups, per-route middleware and HEAD health probes.
Its module contains `cmd/api`, internal config/server/middleware/user/database/health,
versioned SQL migrations, generated sqlc queries, tests and OpenAPI documentation.
Tests in `tests/` use public package interfaces; Go permits `_test.go` beside source too.

## Run

From the repository root:

```sh
docker compose -f backend/user-service/compose.yaml up --build -d user
```

This standalone development stack starts `user` and its PostgreSQL database.
The API is available at http://localhost:8080/api and the local database volume
is retained across restarts. Do not remove it to update code.
The frontend is unchanged and is not yet wired to these endpoints.
No password recovery endpoint is implemented.

Alternatively, with Go 1.27+ and PostgreSQL, set `DATABASE_URL` then `make run`
in `backend/user-service/`. To use an existing database, supply its connection
string instead of starting the standalone development stack's database.

Versioned migrations run automatically under a database advisory lock before serving traffic.
The DB role needs schema creation privileges for migrations. Changes to applied migrations
must be added as new numbered files. sqlc output is committed; regenerate with `make generate`.

## API

See `api/openapi.yaml`. Same-origin JSON endpoints:

- `POST /api/auth/register` — displayName, email, password; returns 201 and a session cookie.
- `POST /api/auth/login` — email, password; returns 200 and a new session cookie.
- `GET /api/auth/me` — current user or 401.
- `POST /api/auth/logout` — JSON `{}`; revokes the session and expires the cookie (204).
- `GET /api/health` — database readiness (200/503).

Errors use `{ "error": "...", "fields": { "email": "..." } }`.
Passwords use bcrypt (8+ Unicode characters, maximum 72 UTF-8 bytes). Emails are trimmed
and lowercased. Duplicate emails return 409. Invalid credentials always return the same 401.
Tokens contain 32 random bytes; PostgreSQL stores only SHA-256 token hashes.
Sessions expire after seven days; logout revokes the token. HttpOnly cookies use SameSite=Lax,
Path=/ and no Domain. Auth responses use no-store. There is no JWT or browser token storage.

## Configuration

- `DATABASE_URL`: required PostgreSQL DSN; never print it in logs.
- `PORT`: defaults to 8080.
- `APP_ORIGINS`: comma-separated allowed browser origins, defaults to localhost:3000 and localhost:5173.
- `COOKIE_SECURE`: defaults to false for local HTTP; set true for public HTTPS.
- `TRUST_PROXY`: false by default; enable only behind a trusted proxy that overwrites X-Real-IP.

The shared registration/login rate limiter allows ten requests per minute per IP, per process.
The standalone `backend/user-service/compose.yaml` binds API port 8080 to loopback.
Behind a trusted reverse proxy, enable TRUST_PROXY in the backend environment to
rate-limit individual client IPs; otherwise requests share the proxy IP limit.
Mutating requests require JSON and reject unapproved Origin/cross-site requests. CORS is not enabled.
For multiple service replicas use a shared limiter; this implementation is process-local.

The root Compose and Jenkins pipeline still refer to the former `backend/` layout;
they have deliberately not been modified. Their build/test paths and service routing
must be updated separately before running the root stack or deploying this microservice.
Deploying this service requires
providing a PostgreSQL connection via `DATABASE_URL` and configuring `APP_ORIGINS`
and `COOKIE_SECURE` for the public address. That deployment integration is a separate step.
Never commit a real `.env` file.

## Tests

With Go installed, from `backend/user-service/`:

```sh
make test
make vet
```

With Docker only, from the repository root:

```sh
docker compose -f backend/user-service/compose.yaml run --rm test
```

This runs unit/HTTP/middleware tests and real PostgreSQL integration tests with the race detector.
Integration tests create isolated schemas and remove them after execution. They verify persistence,
unique emails, token expiry/revocation, migrations and rollback when session creation fails.
For a custom database set `TEST_DATABASE_URL` and run `make test-integration`.
