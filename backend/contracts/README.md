# Internal contracts

## Shared JWT verification

The `authjwt` package is imported by User Service and Video Service. Create a
verifier with `authjwt.New(issuer, jwksURL, clientID, audience)`, passing
`user-service` or `video-service` as the audience. Each service verifies tokens
locally using the same library. User Service also uses the package's unary gRPC
interceptor and `Current(ctx)` helper. Gateway session handling stays separate.

The sources of truth are [user.v1](proto/user/v1/user.proto) for profile calls
and [video.v1](proto/video/v1/video.proto) for streaming uploads.
The backend services reference this module by relative path. Build backend
images from the repository root with `docker compose build`.

Run `sh backend/prepare.sh` once to generate the contracts and update the
contracts, API Gateway and User Service modules. For Video Service, also run
`(cd backend/video-service && go mod tidy)` from the repository root.
For later schema changes run `sh backend/contracts/generate.sh` with the
Go toolchain listed in go.mod. The script installs pinned Buf and Go plugins
into a temporary directory, runs lint and regenerates `gen/`. Commit the
schema and generated files together. Jenkins regenerates the code in a clean container
and fails if the committed files are missing or stale.

Keep existing field numbers and types. Reserve deleted numbers and names.
Add incompatible services under a new package such as `user.v2` and migrate
clients before retiring v1. Keep session details out of messages.
