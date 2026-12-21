# Keycloak on pis07

The `keycloak.yml` playbook targets the existing `gostream-big-env` and
`jenkins` Compose projects under `/opt`. It requires a running Nginx instance
and the `gostream-tools` network.

The playbook backs up the existing `compose.yaml` and `nginx.conf` files
before replacing them with the versions from the repository. It starts
Keycloak and its PostgreSQL database, validates the Nginx configuration,
and updates only the reverse proxy in the CI project. Recreating Nginx
may briefly interrupt access through the SSH tunnel.

## Set the admin password before the first deployment

On the VM, make sure `/opt/gostream-big-env` exists. Run the following
command to save your password as a single line. It hides your input and
overwrites the file only if you enter at least one non-whitespace character.

```sh
sudo bash -c '
set -eu
umask 077
file=/opt/gostream-big-env/keycloak-admin-password
read -rsp "Keycloak admin password: " password
echo
[[ "$password" =~ [^[:space:]] ]] || exit 1
printf "%s\n" "$password" > "$file"
chown root:root "$file"
chmod 0440 "$file"
'
```

Ansible checks the file and sets its permissions without generating or
changing the password. Deployment stops if the file is missing, blank,
or contains more than one line.

Keycloak uses this password when it first initializes its database.
To change the password later, update it in the Admin Console and then
update the file separately.

## Run the playbook from the repository root

Set up SSH access to `mion` and `pis07`, then install `ansible-core`.
Replace `LOGIN` with your university username in all commands. The `-K`
option prompts for the sudo password on the VM. If the jump host requires
a password, first open a multiplexed SSH connection to `mion` or use an SSH key.

```sh
export JENKINS_SSH_USER=LOGIN
ansible-playbook -i infra/ansible/inventory.yml infra/ansible/keycloak.yml -K
```

If both hosts require SSH passwords, you can use two terminals instead.
Verify each host key the first time you connect.

In the first terminal, open a tunnel to the VM's SSH port and leave it running.

```sh
ssh -N -o ExitOnForwardFailure=yes -L 127.0.0.1:2222:192.168.162.227:22 LOGIN@mion.elka.pw.edu.pl
```

In the second terminal, check the hostname and run Ansible through the tunnel.

```sh
export JENKINS_SSH_USER=LOGIN
ssh -p 2222 LOGIN@127.0.0.1 hostname
ansible-playbook -i infra/ansible/inventory.yml infra/ansible/keycloak.yml -kK \
  -e ansible_host=127.0.0.1 -e ansible_port=2222 -e 'ansible_ssh_common_args='
```

## Verify the deployment

Open an SSH tunnel to Nginx on the VM.

```sh
ssh -N -o ExitOnForwardFailure=yes -L 127.0.0.1:8088:127.0.0.1:80 \
  -J LOGIN@mion.elka.pw.edu.pl LOGIN@192.168.162.227
```

In a second terminal, fetch the OpenID Connect discovery document and
check the `issuer` field.

```sh
curl -fsS http://localhost:8088/keycloak/realms/gostream/.well-known/openid-configuration
```

- Open the [Admin Console](http://localhost:8088/keycloak/admin/).
- The expected issuer is `http://localhost:8088/keycloak/realms/gostream`.
- The confidential client `gostream-backend` requires PKCE with S256 and
  the callback URL `http://localhost:8088/api/auth/callback`. Use the
  hostname `localhost` in your browser.
- This HTTP configuration is intended only for access through the SSH
  tunnel. Before enabling public access, configure HTTPS and update the URLs.
- Keycloak runs as a single instance with a local cache. PostgreSQL uses
  the private `identity` network and the `keycloak_data` volume. Neither
  service publishes ports on the host.

## Secrets and subsequent deployments

The `keycloak-admin-password` file contains only the initial password.
Only root can access its parent directory. Compose mounts the file
read-only in the Keycloak container. The admin password stays out of
`.env` files. Changing it in the Admin Console leaves the file unchanged.

The `keycloak-db.env` file stores database credentials. The `keycloak.env`
file contains only `GOSTREAM_CLIENT_SECRET`. Create a permanent administrator
account in the `master` realm, verify that you can sign in, and then remove
the temporary account. Back up the secrets and the database.

Keycloak skips existing realms during startup import. Editing the realm
JSON or changing a password in an environment file does not update
existing accounts or the client.

After deploying the infrastructure, configure the application from
`STREAM-30` separately. The backend needs access to the `gostream-tools`
network and the following environment variables.

- `OIDC_DIAL_ADDR=keycloak:8080`
- `OIDC_ISSUER`
- `OIDC_REDIRECT_URL`
- `OIDC_CLIENT_ID`
- `OIDC_CLIENT_SECRET`

Internal requests also use the `/keycloak` path. The playbook does not
deploy the backend or change Jenkins credentials.
