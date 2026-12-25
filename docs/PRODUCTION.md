# Production readiness and operations

## HTTPS deployment

Run `node scripts/preflight-production.mjs` from the project directory before starting the production profile. It checks that Docker can resolve every required Compose setting and that the private employee workbook is present. It does not start or restart services. The check fails until `POSTGRES_ADMIN_PASSWORD` and the other production values are filled in `.env` or supplied by the host secret manager.

The default Compose setup is for this PC: the app and Jenkins ports bind to localhost. For a public deployment, add a DNS `A`/`AAAA` record for the app domain and allow inbound TCP 80/443 (UDP 443 is optional for HTTP/3). In the ignored `.env`, set:

```env
APP_DOMAIN=desk.example.com
ACME_EMAIL=admin@example.com
CADDY_PROXY_IP=10.250.250.2
CADDY_PROXY_SUBNET=10.250.250.0/24
```

Keep `CADDY_PROXY_SUBNET` separate from existing Docker networks. The app trusts forwarded client addresses only from `CADDY_PROXY_IP`. Caddy obtains and renews the TLS certificate; the production overlay enables release mode and secure session cookies.

Use unique generated passwords for `POSTGRES_PASSWORD`, `POSTGRES_ADMIN_PASSWORD`, `APP_PASS`, and `JENKINS_ADMIN_PASSWORD`. Generate URI-safe random values with `openssl rand -hex 32` (the app database password is embedded in a connection URL). Generate `MFA_ENCRYPTION_KEY` with `openssl rand -base64 32`; keep the same key backed up for the lifetime of enrolled authenticator accounts. Do not commit `.env` or send its values in chat.

The Postgres initialization script creates a separate `ticket_admin` superuser for database maintenance and removes cluster-wide privileges from `ticket_app` on a fresh database. The app keeps ownership of its database because it applies numbered schema migrations at startup. If the database volume already exists, init scripts do not run again; apply this once while connected as the current database administrator, before exposing the service:

```sh
docker compose -f compose.yaml -f compose.production.yaml exec -T postgres psql -U ticket_app -d postgres <<'SQL'
\getenv admin_password POSTGRES_ADMIN_PASSWORD
CREATE ROLE ticket_admin WITH LOGIN SUPERUSER PASSWORD :'admin_password';
ALTER ROLE ticket_app WITH NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS;
SQL
docker compose -f compose.yaml -f compose.production.yaml restart app backup
```

Set `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASS`, and `SMTP_FROM` from your mail provider. In **Users & roles**, set a unique recovery email for every account that needs password recovery. Existing accounts have no recovery email until an admin adds one; the app will not send reset links to accounts with a missing or shared address.

In production, new and changed user passwords must be at least 16 bytes and cannot use a common default. Startup also checks stored user hashes against common defaults and refuses to serve until they are changed. `APP_USER` and `APP_PASS` are needed together only for the first administrator on an empty users table; remove both from the host secret store after that account exists. Changing `APP_PASS` does not reset an existing account. Sign in to **Users & roles** and rotate existing accounts before switching `APP_ENV` to `production`.

## Encrypted offsite backup

Production mode requires a Restic repository and encryption password. Restic encrypts and authenticates the PostgreSQL dump and attachment archive before sending them to the configured S3-compatible repository. Store the repository URL, Restic password, and limited-scope bucket credentials only in `.env` or the host secret manager:

```env
OFFSITE_BACKUP_REQUIRED=true
RESTIC_REPOSITORY=s3:https://<provider-endpoint>/<bucket>/<prefix>
RESTIC_PASSWORD=<unique-random-encryption-password>
RESTIC_KEEP_DAILY=30
AWS_ACCESS_KEY_ID=<bucket-scoped-access-key>
AWS_SECRET_ACCESS_KEY=<bucket-scoped-secret>
AWS_DEFAULT_REGION=<provider-region>
```

Start the production profile after the domain and backup values are set:

```sh
docker compose -f compose.yaml -f compose.production.yaml --profile production up -d --build
```

The app health page reports local and offsite backup status separately. Production is marked as needing attention until an offsite copy of the latest completed local backup exists. Local backup retention and remote Restic retention are configured independently.

For external uptime alerts, point an uptime monitor at `https://<APP_DOMAIN>/readyz` and alert on any non-200 response. `/healthz` is only a process/database liveness check; `/readyz` also checks backups, the employee directory, and partial SMTP configuration without exposing internal details. The app does not send alerts by itself.

## Restore verification and recovery

Run the non-destructive restore drill regularly. It starts a temporary PostgreSQL database, restores the latest local backup (or downloads the matching encrypted snapshot), checks that PostgreSQL can restore its tables, and verifies the attachment archive. The temporary database uses a `tmpfs` data directory and is not the application database:

```sh
docker compose --profile backup-verify run --rm backup-verify
```

For a real recovery, first stop the app and backup worker and protect the current database/attachments. Then run the restore service with the requested UTC timestamp and explicit confirmation:

```sh
docker compose stop app backup
CONFIRM_RESTORE=YES docker compose run --rm restore 20261203T120000Z
docker compose up -d app backup
```

The restore command uses the local backup when present and falls back to the encrypted Restic repository when it is absent. Do not run it against production until the current data has its own protected copy.

## Schema migration tracking

Startup schema changes are recorded in PostgreSQL's `schema_migrations` table and applied in a transaction under a database advisory lock. A fresh deployment records each repository's `0001` baseline; existing databases are upgraded in place and keep their data. Login, password recovery, assistant, and inventory request counters are stored in PostgreSQL so multiple app processes share the same limits. Add a new numbered migration key when changing a repository's models. Never edit an already-applied version. The migration ledger records forward application time; rollback is performed from a verified database backup, not by automatically reversing DDL.

## CI and external integrations

The Jenkinsfile runs `go test ./...`, `go vet ./...`, the npm audit, the UI build, and the Linux build. Configure a Jenkins Pipeline or Multibranch Pipeline for the GitHub repository to execute it. The Render deploy step remains optional and requires the `render-deploy-hook` Jenkins credential.

SMTP email, the employee workbook, and the offsite S3-compatible service are external integrations. SMTP is required in production for self-service password recovery; add its real credentials and the private workbook path in the host secret/config store. This repository intentionally does not contain those secrets. The application stores only an admin-managed recovery email for each account, sends a one-time 30-minute reset link, and invalidates existing sessions after a reset.
