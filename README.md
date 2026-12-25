# 🎫 Auto Ticket System

This service desk supports tickets, tasks, inventory handover and return, employee lookup, notifications, SLA tracking, audit history, a service catalog, and an operations workspace. It loads the employee directory from an Excel workbook and reloads the list on the next lookup after the workbook changes.

The backend uses Go, Gin, and GORM. Docker Compose includes PostgreSQL, a Go and vanilla JavaScript UI, locally built Tailwind CSS, SMTP and Groq integrations, Jenkins CI, and local backup and restore workers. SMTP is optional locally and required for production self-service password recovery. Configure production hosting and secret management for your deployment.

---

## 📁 Project structure

```
auto-ticket-system/
├── main.go                       ← app entry point
├── internal/
│   ├── adapter/                  ← HTTP, PostgreSQL, Excel, SMTP, AI, files
│   ├── usecase/                  ← ticket/task/security/platform workflows
│   ├── domain/                   ← domain models and interfaces
│   └── config/                   ← environment configuration
├── static/                       ← HTML, JavaScript, CSS and local fonts
├── scripts/                      ← backup and restore scripts
├── compose.yaml                  ← app, database, Jenkins and backup services
├── compose.production.yaml       ← HTTPS and required encrypted offsite backup profile
├── deploy/Caddyfile              ← automatic HTTPS reverse proxy
├── Jenkinsfile                   ← CI and optional deployment pipeline
└── .env.example                  ← local configuration template
```

---

## 🚀 Run locally

**1. Install Go** — Download Go 1.26 or later from https://go.dev/dl. Check the installed version:

```bash
go version
```

**2. Download dependencies** (first time only):

```bash
go mod tidy
```

This creates `go.sum` and downloads the following packages:

| Package | Purpose |
|---|---|
| `github.com/gin-gonic/gin` | Web framework |
| `gorm.io/gorm` | ORM |
| `gorm.io/driver/postgres` | PostgreSQL driver |
| `github.com/glebarez/sqlite` | Local SQLite (pure Go; no gcc or CGO required) |
| `github.com/xuri/excelize/v2` | Excel workbook support |
| `gopkg.in/mail.v2` | SMTP email |
| `github.com/joho/godotenv` | `.env` file loading |

**3. Create `.env`:**

```bash
cp .env.example .env

```

On a fresh clone, run `go run . -sample-excel` to create the synthetic workbook before starting the app. The real employee workbook is intentionally not included.

For a local smoke check, no additional settings are required. If `DATABASE_URL` is commented out, the app uses local SQLite (`tickets.db`). If SMTP is not configured, tickets are still saved, but email is not sent; the app logs this condition.

**4. Run the app:**

```bash
go run .
```

Open **http://localhost:8080** in a browser and try searching for "Rah".

---

## 📊 `employees.xlsx` format

Create a sample workbook with:

```bash
go run . -sample-excel      # Creates a sample workbook if employees.xlsx does not exist.
```

Rules:

- Only the configured worksheet is read; the header row is skipped.
- Columns: `A: Name | B: EmployeeID | C: Department | D: Email | E: Phone`
- Format the **Phone** column as Text in Excel (select the column → Format Cells → Text). If Excel converts a number, the app restores the leading `0` for Bangladeshi mobile numbers.
- Multiple employees can share a name. Keep **EmployeeID** unique; the UI marks duplicate names so users can choose by ID or department.
- Bengali employee names are supported.
- Save the workbook and the app reloads it on the next search; no restart is needed.

---

## 📧 Configure Brevo SMTP

1. Create an account at https://www.brevo.com.
2. Under **Senders, Domains & Dedicated IPs → Senders**, add and verify the address that will send email. Authenticating your own domain can help reduce spam classification.
3. Open the **SMTP & API → SMTP** tab:
   - **Login** (for example, `8a1b2c001@smtp-brevo.com`) → `SMTP_USER`
   - **Generate a new SMTP key** → copy the key to `SMTP_PASS` (this is not an API key)
4. Add these values to `.env`:

```env
SMTP_HOST=smtp-relay.brevo.com
SMTP_PORT=587
SMTP_USER=8a1b2c001@smtp-brevo.com
SMTP_PASS=xsmtpsib-xxxxxxxx
SMTP_FROM=you@yourdomain.com      # Address verified in step 2.
SMTP_FROM_NAME=Auto Ticket System
```

> ⚠️ `SMTP_FROM` must be a verified sender. The Brevo login (`...@smtp-brevo.com`) cannot be used as the sender address.
>
> Brevo's free plan has a daily sending limit. Check Brevo for the current allowance before relying on it for office-wide email.

---

## Groq AI Ticket Assistant

The chat assistant below the ticket form extracts the employee name, problem description, and optional assignee to create a ticket. Tickets are always created with `pending` status. If a name is ambiguous, the assistant shows employee options and requires the correct employee to be selected before creating the ticket. The Groq API key stays on the server and is never sent to the browser.

Create an API key in the Groq Console and store it in the local `.env` file or deployment secret manager:

```env
GROQ_API_KEY=your_rotated_groq_api_key
GROQ_MODEL=openai/gpt-oss-20b
```

Restart the app after changing the key. Never commit API keys to GitHub. If the key is not set, the chat assistant is disabled while the standard ticket form remains available.

---

## 🐘 Configure Neon PostgreSQL

1. Create a Neon account at https://neon.tech and create a **Project**. Choose a region close to your users.
2. Open **Dashboard → Connect** and copy the connection string.
3. Add it to `.env`:

```env
DATABASE_URL=postgresql://user:pass@ep-xxx.ap-southeast-1.aws.neon.tech/neondb?sslmode=require
```

The app creates its tables on startup using versioned GORM migrations. If a Neon connection string includes `channel_binding=require`, the app removes that parameter automatically.

---

## ☁️ Production deployment

The former one-service Render recipe did not configure several settings that this app now requires in production, including secure cookies, a trusted proxy, MFA encryption, and verified offsite backups. Do not use that abbreviated recipe as a production deployment. The complete maintained production path is Docker Compose with Caddy, PostgreSQL, SMTP, persistent attachment storage, and encrypted offsite backups; follow [Production readiness and operations](docs/PRODUCTION.md).

A PaaS deployment needs an equivalent persistent attachment store and scheduled backup worker in addition to a managed PostgreSQL database. This repository does not currently provide a complete PaaS-specific worker and storage configuration. Keep `APP_ENV` out of `production` until those services and all required secrets are configured; the app will otherwise reject production startup or fail its readiness checks.

Never commit `employees.xlsx`, `.env`, database credentials, SMTP credentials, MFA keys, or AI API keys. Rotate any credentials that have been shared outside the deployment secret store.

---

## 🔌 API

| Method | Path | Purpose |
|---|---|---|
| GET | `/api/search?q=Rahim` | Partial, case-insensitive Excel lookup (up to 5 matches) |
| POST | `/api/tickets` | Create a ticket — `{"name": "...", "status": "done" \| "pending", "employee_id": "optional", "problem": "...", "assigned_to": "optional"}` |
| PUT | `/api/tickets/:id/assignee` | Assign, update, or clear an assignee — `{"assignee":"name"}` (send an empty value to clear) |
| POST | `/api/tickets/:id/done` | Change a pending ticket to Done and send email (`:id` can be the database ID or ticket number) |
| GET | `/api/tickets/:id` | Get one ticket; `email_sent_at` indicates whether email was sent |
| GET | `/api/tickets?status=pending&limit=50` | List tickets (admin) |
| GET | `/healthz` | Health check |

**POST /api/tickets response codes:** `201` created · `400` invalid input · `404` employee not found · `409` duplicate employee name (the response includes `matches`; retry with `employee_id`)

`problem` is required (up to 2,000 characters); `assigned_to` is optional (up to 100 characters).

When `employee_id` is provided, the employee is matched exactly. The UI always sends it, so tickets are created for the correct employee even when names are duplicated.

### Test with curl

```bash
CSRF=$(curl -fsS -c ost-cookies.txt -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"YOUR_ADMIN_PASSWORD"}' \
  http://localhost:8080/api/auth/login | jq -r .csrf_token)

curl -b ost-cookies.txt "http://localhost:8080/api/search?q=rah"

curl -b ost-cookies.txt -X POST http://localhost:8080/api/tickets \
  -H "X-CSRF-Token: $CSRF" \
  -H "Content-Type: application/json" \
  -d '{"name":"Rahim Uddin","status":"pending","problem":"Email access issue","assigned_to":"IT Support"}'

curl -b ost-cookies.txt -H "X-CSRF-Token: $CSRF" -X POST http://localhost:8080/api/tickets/TKT-20260410-4821/done

curl -b ost-cookies.txt "http://localhost:8080/api/tickets?status=pending"
```

For API access, save the login cookie jar and send the returned CSRF token as `X-CSRF-Token` on write requests. `jq` is used above to read the token from the login response.

---

## ⚙️ How it works

- **Ticket number:** `TKT-000001`, `TKT-000002`, … — assigned in increasing order by a database counter. Existing ticket numbers are retained.
- **Email:** Sent asynchronously only when a ticket is marked `done`, after it is saved to the database. The API responds immediately. Failed sends are retried three times; the ticket remains saved if all attempts fail. On success, `email_sent_at` is updated and the UI shows "📧 Email sent".
- **Safe repeated clicks:** Marking the same pending ticket done multiple times sends only one email.
- **Pending list:** Open **⏳ Pending tickets** at the bottom of the home page to mark a ticket done later.
- **Shutdown:** The app waits for in-progress email sends to finish, up to 25 seconds.

---

## 🛠️ Troubleshooting

| Problem | Solution |
|---|---|
| `could not read Excel workbook` | Check that `employees.xlsx` is available, or run `go run . -sample-excel`. |
| Email is not sent locally | Check the logs. `535 Authentication failed` usually means `SMTP_USER` or `SMTP_PASS` is wrong; use the SMTP key, not an API key. Verify the sender address. |
| Email times out on a hosted service | Check the SMTP port; use `SMTP_PORT=2525` if the host blocks port `587`. |
| Email is classified as spam | Authenticate your domain with Brevo (SPF/DKIM). |
| Leading `0` is missing from a phone number | Format the Phone column as Text in Excel. |
| Bengali employee names do not display | Check that `/fonts/hind-siliguri/index.css` returns `200`, then refresh the page. |
| Neon connection error | Check that the connection string includes `sslmode=require`. |

---

## 🔧 Environment variables

| Variable | Default | Purpose |
|---|---|---|
| `PORT` | `8080` | Server port (set by Render when hosted) |
| `DATABASE_URL` | — | PostgreSQL when set; otherwise SQLite |
| `SQLITE_PATH` | `tickets.db` | Local SQLite file |
| `EXCEL_PATH` | `employees.xlsx` | Employee workbook path |
| `SMTP_HOST` / `SMTP_PORT` | — / `587` | Brevo uses `smtp-relay.brevo.com`; some hosts may require `2525` |
| `SMTP_USER` / `SMTP_PASS` | — | Brevo login and SMTP key |
| `SMTP_FROM` / `SMTP_FROM_NAME` | `SMTP_USER` / `Auto Ticket System` | Sender address and display name |
| `MAIL_IMAP_HOST` / `MAIL_IMAP_PORT` | — / `993` | Secure IMAP server for a dedicated task inbox |
| `MAIL_IMAP_USER` / `MAIL_IMAP_PASSWORD` | — | Task inbox credentials; keep the password only in the ignored local `.env` or production secret store |
| `MAIL_IMAP_FOLDER` / `MAIL_POLL_INTERVAL` | `INBOX` / `1m` | Mail folder and polling interval; only unseen mail is processed |
| `GROQ_API_KEY` | — | Server-side Groq key for the chat assistant |
| `GROQ_MODEL` | `openai/gpt-oss-20b` | Model used to extract ticket details |
| `ATTACHMENT_DIR` | `attachments` | Uploaded ticket/task files; use persistent storage in production |
| `APP_USER` / `APP_PASS` | — | Initial administrator credentials, used only when the users table is empty |
| `SESSION_COOKIE_SECURE` | `false` locally | Set `true` when served over HTTPS; enables the Secure session cookies |
| `MFA_ENCRYPTION_KEY` | — | Required in production; 32-byte base64 key for encrypted authenticator secrets; keep it backed up |
| `EMAIL_WEBHOOK_SECRET` | — | Optional HMAC secret for signed inbound email-to-ticket webhook; use 32+ random characters |
| `SLA_BUSINESS_HOURS` | `false` | Count SLA target time only within the configured local work calendar |
| `SLA_BUSINESS_START` / `SLA_BUSINESS_END` | `09:00` / `17:00` | Local workday opening and closing time |
| `SLA_BUSINESS_DAYS` | `Mon,Tue,Wed,Thu,Fri` | Comma-separated local workdays; use three-letter weekday names |
| `SLA_HOLIDAYS` | — | Optional comma-separated local dates in `YYYY-MM-DD` format |
| `APP_TIMEZONE` | `Asia/Dhaka` | Time zone used for ticket dates and email timestamps |
| `GIN_MODE` | `debug` | Set to `release` in production |


### Employee data source

The real `employees.xlsx` workbook is excluded from Git because it contains employee identifiers and contact details. On a fresh clone, run `go run . -sample-excel` to create synthetic demo data. For real use, provide the workbook through a private local or deployment path and set `EXCEL_PATH` accordingly. The loader reads the `Master File` worksheet and uses official `DS Mail` only; personal email is never used as a fallback.


## Local PostgreSQL with Docker

Docker Desktop must be running. The checked-in `compose.yaml` starts PostgreSQL 16 on host port `55432`, with persistent data in a named Docker volume. This port is separate from the usual PostgreSQL ports.

1. Copy `.env.example` to `.env`. The example is configured for the local Docker database.
2. Start PostgreSQL: `docker compose -p auto-ticket-system up -d --wait postgres`
3. Start the app from this folder: `go run .`
4. Open `http://localhost:18080`. Check `http://localhost:18080/healthz` for the app and database status.

The local database credentials in `.env.example` are for development only. Ticket records persist when the container restarts. Stop PostgreSQL with `docker compose -p auto-ticket-system stop postgres`; keep the named volume to preserve data.

## Application architecture

The application follows a layered flow while keeping `go run .` as the local entry point:

```mermaid
flowchart LR
    Browser --> HTTP[HTTP adapter]
    HTTP --> UseCase[Ticket use case]
    UseCase --> Domain[Domain models and repository port]
    Postgres[PostgreSQL / SQLite adapter] -.implements.-> Domain
    Excel[Excel employee adapter] -.implements.-> UseCase
    SMTP[SMTP email adapter] -.implements.-> UseCase
    Main[main.go] --> App[Application composition root]
    App --> Config[Environment config]
    App --> HTTP
    App --> UseCase
    App --> Postgres
    App --> Excel
    App --> SMTP
```

Business rules and ticket lifecycle live in the use case layer. The PostgreSQL/SQLite, Excel, SMTP, and Gin integrations sit in adapters, so those libraries do not define the business flow.

The Admin Panel is available at `/admin`. Ticket creation accepts a required problem description and optional assignee. In the Admin Panel, the description is visible and the assignee can be changed or cleared. Both fields are saved in PostgreSQL.

## User accounts, roles, and audit history

On first startup, `APP_USER` and `APP_PASS` create the initial administrator only when the database has no user accounts. New and changed passwords use Argon2id hashes; existing bcrypt hashes remain valid. After startup, manage accounts at `/admin/users`; changing the environment variables later does not overwrite database passwords. Usernames and display names accept up to 256 characters. Passwords can be any non-empty value up to 8 KiB; the UI has no password length cap. Role choices are the supported `admin`, `manager`, and `agent` permissions.

The initial roles are:

- **Admin:** all ticket and task operations, user management, and audit history.
- **Manager:** ticket and task operations, plus read-only audit history.
- **Agent:** sees assigned tickets and tasks, can update their status, and cannot reassign work.

Admins can deactivate accounts or change their role. Add a unique recovery email for each account in **Users & roles**. Users can change a password from `/account/security` or use **Forgot password?** on the sign-in page; email reset links expire after 30 minutes and revoke all active sessions. The final active administrator cannot be deactivated or demoted. The audit page at `/admin/audit` records each authenticated write request's actor, role, action, route, response code, IP address, browser, and time. It intentionally does not store request bodies or passwords. Sign-in uses database-backed sessions, CSRF tokens, a 20-attempt per-IP login limit, and optional TOTP authenticator MFA at `/account/security`. Set `SESSION_COOKIE_SECURE=true` behind HTTPS. Generate `MFA_ENCRYPTION_KEY` with `openssl rand -base64 32`, store it in a secret manager, and keep the same value for the lifetime of enrolled MFA accounts.

## Automatic work alerts

The background scanner runs every five minutes. It creates an in-app alert when an open ticket's SLA is within four hours or overdue, and when an open task is due within 24 hours or overdue. Task due dates are treated as the end of that date in `APP_TIMEZONE`. Alerts are saved once per user and work item, so repeated scans do not create duplicates. They appear from the bell on the ticket, task, and admin pages and can be marked read individually or all at once.

Work alerts go only to the active account whose username or display name matches the assignee. Unassigned work and unmatched assignees do not trigger a work alert. Ticket and task alerts stay visible until the work is completed; other alerts can be marked read. These are in-app alerts; SMTP and browser push are not required.

## Ticket and task work history

Ticket Admin, Task Admin, and the task board provide a **History** action for each item. The timeline records creation, status, assignee, priority, due-date, and task-detail changes, with the acting account and timestamp. Team members can add internal work notes up to 2,000 characters. Timeline entries are stored separately from the security audit log; notes are visible to authenticated service-desk accounts and are rendered as plain text.

The same History panel supports private work-item attachments: PDF, PNG/JPG/GIF/WEBP images, TXT, and CSV files up to 10 MB each. Uploads are checked against their file content, stored outside the public static directory under generated names, and downloaded only through the authenticated API. Docker Compose persists them in the `ticket-attachments` volume across rebuilds. Set `ATTACHMENT_DIR` to a persistent disk path on hosted deployments; back up that directory together with the database.

Ticket Admin and Task Admin can export CSV files using the current filters. Ticket exports follow the selected day, status, and search text; task exports follow status and search text. Files include a UTF-8 BOM for spreadsheet compatibility, protect user-entered text from spreadsheet formula execution, and export up to 10,000 matching records at a time. If more records match, narrow the filters and export again.

## Backups and restore

See [Production readiness and operations](docs/PRODUCTION.md) for HTTPS, required production secrets, encrypted Restic off-site backups, restore drills, and recovery steps.

Docker Compose runs a backup worker immediately at startup and then every 24 hours by default. It writes a verified PostgreSQL custom-format dump and a matching attachment archive to the `ticket-backups` named volume, retaining 30 days. Change `BACKUP_INTERVAL_SECONDS` or `BACKUP_RETENTION_DAYS` in `.env` to adjust this. Set `RESTIC_REPOSITORY` and `RESTIC_PASSWORD` to send encrypted copies to an S3-compatible repository. Local backup freshness and required offsite-copy freshness are visible on the health page. For restore, protect the current data, stop the app and backup worker, then run the restore-only service. This replaces database objects and extracts the archived attachments:

```sh
docker compose stop app backup
CONFIRM_RESTORE=YES docker compose run --rm restore 20261128T120000Z
docker compose up -d app backup
```

Replace the timestamp with the prefix shown by `docker compose logs backup` or the matching `.dump` filename. Keep a copy of the same MFA encryption key when restoring a database with enrolled MFA users.

## Operations workspace

Open `/workspace` for the service catalog, searchable knowledge base, equipment register, change planning, and incident/problem tracking. Service cards can prefill a ticket request, and matching published support guides appear while the issue is typed. A ticket can link an asset tag; when an employee is selected, their assigned equipment tags are offered as suggestions. Agents can browse services and guides, register a change, create an incident or problem record, and search equipment. Managers and admins can curate catalog entries and articles, maintain asset records, approve/reject/schedule changes, and advance incident recovery states. Writes use the normal signed-in session, CSRF protection, role checks, and audit log. Database tables are created automatically on startup; existing ticket and task records are kept.

Inventory history at `/inventory` and the Inventory Admin page supports filtering by employee name/ID, equipment, department, notes, movement type, and date range. Use **Previous/Next** to browse all recorded movements or **Download CSV** to export matching history. Legacy issue/return records are copied into the movement history during startup when a matching movement is missing. New inventory records can store supplier, purchase date, and warranty expiry; the admin overview flags expired and next-30-day warranties. Individually tracked laptop/PC devices can be marked good, damaged, or under repair; devices on hold cannot be issued. Managers can transfer an active assignment to a directory employee while retaining the previous holder in the movement history. Metadata edits are also recorded. Transactions that were never saved in the issue table cannot be recreated by this backfill.

Admins and managers can open **System health** from the navigation rail at `/admin/health`. It reports database connectivity, local and required offsite backup status, SMTP configuration, and employee workbook reload status/count. External monitors can check `/readyz` and alert on non-200 responses. Configure a production HTTPS domain and backup repository using [Production readiness and operations](docs/PRODUCTION.md).

Ticket Admin can pause an SLA while the service desk is waiting for a requester and resume it when work continues. The due time is extended by the pause duration, and the alert scanner skips paused tickets. Priority changes are disabled until the SLA timer is resumed. Pause/resume actions are recorded in ticket history.

### Inbound email to ticket

The application exposes a provider-neutral signed endpoint at `POST /integrations/email/inbound`. Set `EMAIL_WEBHOOK_SECRET` in the server secret store to a random value at least 32 characters long. Configure the inbound mail provider to POST the raw JSON envelope below and set `X-Email-Timestamp` to the current Unix time. Set `X-Email-Signature` to `sha256=` plus the lowercase hex HMAC-SHA256 of `timestamp + "." + raw_body`, using the configured secret. The timestamp must be within five minutes. The message ID is persisted to suppress duplicate delivery. The sender address must exactly match one official employee email in the workbook; unmatched or ambiguous senders are rejected instead of creating tickets under the wrong person. Configure the mail gateway to validate sender authenticity before signing events.

```json
{"message_id":"<mail-provider-id@example.com>","from":"employee@example.com","subject":"Laptop cannot connect","text":"Wi-Fi disconnects after sign-in."}
```

The ticket description preserves the subject and text, limited to the current 2,000-character ticket field. Replies whose subject contains a ticket number such as `TKT-000123` are appended to that ticket's history when the sender matches the original requester. The endpoint does not read an inbox itself; connect an inbound mail provider or mail gateway that can send this signed webhook. Keep the webhook secret private and rotate it through the deployment secret store if it is exposed.

### Incoming mailbox to task

The optional mailbox worker uses IMAP over TLS to poll a dedicated task mailbox. Set `MAIL_IMAP_HOST`, `MAIL_IMAP_USER`, and `MAIL_IMAP_PASSWORD` together; the worker checks the configured folder (default `INBOX`) every minute. Each unseen message becomes one pending task: the subject is the title and the cleaned body text is the task details. Common email signature blocks are removed. The sender's email local part (before `@`) is matched to an active account username or email; when found, the account display name is saved as `Created by`. If it does not match an account, the email local part is used. If an email has no plain-text part, its HTML text is used. Attachment files are not copied into task storage. Messages larger than 2 MB still create a task with a note to open the original in the mailbox.

The first CC address that matches an active account by username or email local part (before `@`) becomes the assignee. If CC is empty, or none of its addresses match an active account, the task remains `Unassigned`.

Tasks store a unique source message ID so retries or app restarts do not create duplicates. A message is marked as read only after its task is saved. Leave messages unread until the worker processes them. This mailbox worker creates tasks; the signed email webhook above remains a separate email-to-ticket integration.

## Ticket priority and response targets

Tickets are assigned an initial priority from issue keywords in Bangla, Banglish, or English. The rule-based estimate does not limit or rewrite the issue description; unrecognized descriptions default to Medium. Admins can change priority from the ticket list. Response targets are Urgent 4 hours, High 8 hours, Medium 24 hours, and Low 72 hours. By default these count elapsed hours. Set `SLA_BUSINESS_HOURS=true` to count only local work hours; configure the timezone with `APP_TIMEZONE`, set workday start/end and days, and list holidays in `SLA_HOLIDAYS`. The Admin Panel shows overdue and due-within-four-hours counts for the selected date range and the target beside each ticket. The existing alert scanner notifies relevant agents and managers when the target is near or overdue.

Tickets can move between Pending, In progress, and Done. The dashboard's open-ticket queue includes both Pending and In progress work; the separate admin status filter can show each stage or reopen a completed ticket.

## Run with Docker Compose

Copy `.env.example` to `.env` and set unique values for `APP_PASS` and `POSTGRES_PASSWORD` before starting. Keep the private employee workbook as `employees.xlsx` in the repository root; it is excluded from the Docker build and mounted read-only into the app container. Then run:

```bash
docker compose up --build -d
docker compose ps
```

Open `http://localhost:18080` and sign in with the `APP_USER` and `APP_PASS` values from `.env`. PostgreSQL data is stored in the `ticket-postgres-data` named volume and survives container rebuilds. Stop the app with `docker compose down` (this keeps the database volume).
