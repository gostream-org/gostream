# Internal contracts

The source of truth for profile calls is [user.v1](proto/user/v1/user.proto).
Both Go applications reference this module by relative path. Build backend
images from the repository root with `docker compose build`.

`GetMe` returns the authenticated user's public UUID, display name and email.
Set `GetMeRequest.include_uploads` to fetch the user's video IDs and titles
in the same call. The service derives ownership from the verified identity.

Run `sh backend/prepare.sh` once to generate the contracts and update all three
Go modules. For later schema changes run `sh backend/contracts/generate.sh` from the repository root with the
Go toolchain listed in go.mod. The script installs pinned Buf and Go plugins
into a temporary directory, runs lint and regenerates `gen/`. Commit the
schema and generated files together. Jenkins regenerates the code in a clean container
and fails if the committed files are missing or stale.

Keep existing field numbers and types. Reserve deleted numbers and names.
Add incompatible services under a new package such as `user.v2` and migrate
clients before retiring v1. Keep session details out of messages.
