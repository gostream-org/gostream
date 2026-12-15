# Backend microservices

Each service is an independent Go module with its own image, migrations and tests.

```text
backend/
└── user-service/
    ├── cmd/api/
    ├── internal/
    ├── db/
    ├── api/openapi.yaml
    ├── Dockerfile
    ├── compose.yaml
    ├── go.mod
    └── go.sum
```

## User service

Registration, login, session lookup and logout. See [user-service/README.md](user-service/README.md).
The standalone Compose service is named `user`.

From the repository root:

```sh
docker compose -f backend/user-service/compose.yaml up --build -d user
```

Run all service tests, including PostgreSQL integration tests:

```sh
docker compose -f backend/user-service/compose.yaml run --rm test
```

The frontend and root infrastructure have not been modified. The root Compose build context
and Jenkins build/test paths still target the old `backend/` layout and must be adapted
before using those entry points with the new service structure.
