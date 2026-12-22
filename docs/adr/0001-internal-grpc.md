# ADR 0001 — gRPC for synchronous service calls

Accepted for STREAM-30.

## Decision

Keep REST and OpenAPI at the browser boundary. Define synchronous internal
operations in versioned Protobuf packages. Generate Go clients and servers
with Buf. The first operation is GetMe. It accepts an empty request because
the verified issuer and subject determine the profile.

The gateway owns the session, refreshes the access token and sends only that
token in authorization metadata. User Service verifies the signature and claims
using Keycloak JWKS. Preview uses server-authenticated TLS with a private CA.
Local Compose permits plaintext on the isolated api network. HTTP health
checks remain available for Compose.

## C4 container view

```mermaid
C4Container
  Person(viewer, "Viewer")
  System_Ext(kc, "Keycloak")
  System_Boundary(app, "GoStream") {
    Container(ui, "Browser UI", "React")
    Container(gw, "API Gateway", "Go")
    Container(us, "User Service", "Go")
    ContainerDb(sessions, "Sessions", "PostgreSQL")
    ContainerDb(profiles, "Profiles", "PostgreSQL")
  }
  Rel(viewer, ui, "Signs in")
  Rel(ui, gw, "REST and session cookie", "HTTP")
  Rel(gw, kc, "OIDC")
  Rel(gw, sessions, "Reads and refreshes sessions", "SQL")
  Rel(gw, us, "GetMe with access JWT", "gRPC")
  Rel(us, kc, "Fetches JWKS")
  Rel(us, profiles, "Finds or creates a profile", "SQL")
```

## C4 component view

```mermaid
C4Component
  Container_Boundary(gw, "API Gateway") {
    Component(session, "RequireUser", "Go", "Checks session and refreshes token")
    Component(handler, "Profile handler", "HTTP", "Maps JSON, deadlines and errors")
    Component(client, "UserServiceClient", "gRPC", "Sends bearer metadata")
  }
  Container_Boundary(us, "User Service") {
    Component(auth, "Unary interceptor", "Go", "Verifies JWT")
    Component(profile, "GetMe", "gRPC", "Resolves verified identity")
    Component(db, "Profile queries", "sqlc", "Reads and creates profiles")
  }
  Rel(session, handler, "Access token in context")
  Rel(handler, client, "Empty request")
  Rel(client, auth, "GetMe")
  Rel(auth, profile, "Verified identity")
  Rel(profile, db, "Issuer and subject")
```

## Consequences

The gateway explicitly maps protobuf int64 to a JSON number and gRPC errors
to HTTP status codes. The two services share a build context for generated
contracts. This adds a generation step and certificate maintenance. The
five-second call deadline limits waiting. Deploy both services together
during the transition from HTTP.
