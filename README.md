# GoStream project

See [Keycloak on pis07](infra/ansible/KEYCLOAK.md) for the SSH tunnel and targeted Ansible deployment.

## Local development

Set the required local credentials listed in `.env.example` in the ignored root
`.env`. Generate each secret separately with `openssl rand -hex 32`.
Run `docker compose up -d --build --wait` and open http://localhost:3000.

Open [Swagger UI](http://localhost:3000/swagger/) to explore the
[API Gateway specification](backend/api-gateway/api/openapi.yaml).
For protected requests, sign in at http://localhost:3000 in the same browser
before using **Try it out**. Swagger UI runs only in local Compose.

If your Keycloak realm already exists, run `sh infra/keycloak/add-user-audience.sh`
after starting the stack. This adds the audience required by User Service.
See [API Gateway](backend/api-gateway/README.md) for the login flow, existing
realm setup, preview requirements and [User Service](backend/user-service/README.md)
for JWT verification.

## One SSH tunnel for all applications

Nginx in the CI stack listens on server `127.0.0.1:80`. It routes browser
requests across the shared external Docker network `gostream-tools`:

| Application | URL through the default tunnel |
| --- | --- |
| GoStream | http://127.0.0.1:8088/ |
| Jenkins | http://127.0.0.1:8088/jenkins/ |
| Nexus | http://127.0.0.1:8088/nexus/ |
| Grafana | http://127.0.0.1:8088/grafana/ |
| MinIO Console | http://127.0.0.1:8088/minio/ |
| Prometheus | http://127.0.0.1:8088/prometheus/ |
| SonarQube | http://127.0.0.1:8088/sonarqube/ |

Only one SSH port forward is required. Service ports remain internal or bound
to server loopback for compatibility and diagnostics. The database, exporters
and build agents do not need browser routes.

MinIO uses the internal S3 endpoint `http://minio:9000`. Only its console
is proxied. Configure `MINIO_ROOT_USER` and `MINIO_ROOT_PASSWORD` in
`/opt/gostream-big-env/minio.env` on the VM. Ansible preserves existing
credentials and creates the file with user `gostream` and a random password
only if missing. After editing, run
`sudo docker compose -f /opt/gostream-big-env/compose.yaml up -d minio`.

### Deploy

Run from the repository root with Ansible installed and SSH/sudo access:

```bash
export JENKINS_SSH_USER=username
export JENKINS_SSH_HOST=192.168.162.227
export JENKINS_SSH_JUMP_HOST=mion.elka.pw.edu.pl
ansible-playbook -i infra/ansible/inventory.yml infra/ansible/ci.yml
ansible-playbook -i infra/ansible/inventory.yml infra/ansible/big_env.yml
```

A first CI deployment needs `SONAR_DB_PASSWORD`; existing installations reuse
its deployed value. Agent secrets are preserved unless supplied again.
The playbooks create the shared Docker network and retain existing data volumes.
Deploy when no Jenkins jobs are running, because context path changes restart
Jenkins, Nexus, SonarQube and monitoring services.

Deploy GoStream using the updated pipeline on `main` so its frontend joins the
shared network. Until that deployment, the `/` route may return 502. An app not
running yet affects its own route; Nginx can start without the monitoring/app
stacks and refreshes container addresses using Docker DNS.

After migration update these saved UI settings:

- Jenkins → Manage Jenkins → System → Jenkins URL:
  `http://127.0.0.1:8088/jenkins/`.
- Jenkins SonarQube installation URL: `http://sonarqube:9000/sonarqube`.
  The pipeline also supplies this scanner URL explicitly.
- SonarQube Server base URL: `http://127.0.0.1:8088/sonarqube`.
- Existing external integrations/bookmarks must use the new application prefixes.

The Nexus Docker registry retains host address `127.0.0.1:8081` through an
Nginx compatibility listener. CI uses `nginx:8081` for publishing/scanning;
image names in `compose.deploy.yaml` keep their existing addresses. Registry
HTTP requests are mapped to `/nexus/repository/<repository>/v2/`, with
`gostream` and `trivy-ghcr` preserving their existing image prefixes. The
repository-free `/v2/` login probe uses the `gostream` repository. Token realm
URLs are passed through and upload Location headers are translated back to
the public registry namespace. The CI playbook also checks `/v2/`, accepting
200 or an authentication challenge (401) and rejecting 404.
Verify image push/pull with the existing repository credentials after migration.

### Connect

```bash
ssh -N -o ExitOnForwardFailure=yes \
  -L 127.0.0.1:8088:127.0.0.1:80 \
  -J username@mion.elka.pw.edu.pl username@192.168.162.227
```

Alternatively put SSH variables in `.env` (see `.env.example`) and run:

```bash
./infra/helpers/ci.sh
```

Choose another local port using `./infra/helpers/ci.sh proxy 8888`.
When changing the browser address, export the matching `GRAFANA_ROOT_URL`
(e.g. `http://127.0.0.1:8888/grafana/`) before deploying `big_env.yml`, and update
Jenkins/SonarQube public URL settings. For MinIO export
`MINIO_BROWSER_REDIRECT_URL=http://127.0.0.1:8888/minio/` before the same deployment. Grafana defaults to the port 8088 URL.
Ansible reads exported environment variables; the tunnel helper also reads `.env`.

### Validate

```bash
SONAR_DB_PASSWORD=validation-only docker compose -f infra/ci/compose.yaml config --quiet
MINIO_ENV_FILE=/dev/null docker compose -f infra/big_env/compose.yaml config --quiet
IMAGE_TAG=validation-only docker compose -f compose.deploy.yaml config --quiet
ansible-playbook -i infra/ansible/inventory.yml infra/ansible/ci.yml infra/ansible/big_env.yml --syntax-check
```

After deployment open every URL in the table, check Grafana Live and a Jenkins
job with both agents, and verify Nexus image push/pull. Check that Prometheus
still collects metrics and Grafana can query its existing datasource.

## Internal profile API

See the [gRPC decision and C4 diagrams](docs/adr/0001-internal-grpc.md) and
[contract generation guide](backend/contracts/README.md). Local Compose
uses the internal api network without publishing the RPC port to the host.

Before deploying the new pair of backend images, provision the Docker host
using Ansible with the community.crypto collection and the SSH environment
described above.

```sh
ansible-playbook -i infra/ansible/inventory.yml infra/ansible/ci.yml --tags grpc_tls
```

The CA key stays in the root-only directory /opt/gostream/grpc-tls on the VM.
The gateway mounts only ca.crt. User Service mounts server.crt and server.key
read-only. Rerun the playbook at least every two weeks. It renews the server
certificate within 30 days of expiry. After renewal recreate the containers
to reload the bind mounts, using the active deployment environment and tag.

```sh
docker compose -f compose.deploy.yaml up -d --force-recreate --wait user-service api-gateway
docker compose -f compose.deploy.yaml exec -T api-gateway /app/server check-grpc
```

The deployment checks both /api/hello and an anonymous GetMe call that must
return Unauthenticated. To verify the authenticated path, sign in, request
/api/v1/users/me twice and confirm a stable numeric id. Repeat after access
token expiry within the session lifetime. Log out and confirm HTTP 401.
For rollback redeploy the previous revision of the Compose file and deploy
script together with both images at that revision. No database rollback is needed.

## Correlating requests in Loki

Copy the `X-Request-ID` response header from the browser's Network tab.
The gateway validates a single optional client ID or generates a random ID.
It forwards the same value as gRPC metadata `x-request-id`. User Service
sets it in the request context before JWT verification. IDs are for diagnostics
only. Never put credentials or personal data in them.

In Grafana Explore, select Loki and replace the example ID in this LogQL query.

```logql
{service=~"api-gateway|user-service"} | json | request_id="abc-123"
```

Alloy collects preview container logs. Keep request IDs in JSON to avoid a
Loki stream per request. For local Compose use `docker compose logs api-gateway user-service`.
Request logs include `service`, `request_id`, `protocol`, `method`, `status` and
`duration_ms`. HTTP adds the route template and uses numeric status codes.
gRPC uses the full method name and a symbolic status. Client disconnects
before a response are logged as 499. Successful health checks are DEBUG.
Look for `operation`, `error_type` and PostgreSQL `sqlstate` on failures.

## Video upload (local MVP)

See [Video Service](backend/video-service/README.md) for additional local secrets,
upload instructions and limits. New uploads publish `video.uploaded` through a
transactional outbox to local Kafka. Media processing is not implemented yet.
