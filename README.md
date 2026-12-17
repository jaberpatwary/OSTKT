# 🎫 Auto Ticket System

এই Service Desk-এ ticket, task, inventory handover/return, employee lookup, notifications, SLA, audit history, service catalog এবং operations workspace আছে। Employee directory Excel workbook থেকে পড়ে; workbook পরিবর্তন হলে app পরের lookup-এ তালিকাটি reload করে।

Backend Go + Gin + GORM-এ তৈরি। Docker Compose-এ PostgreSQL, Go/vanilla JavaScript UI, locally built Tailwind CSS, SMTP/Groq integration, Jenkins CI এবং local backup/restore worker রয়েছে। SMTP local-এ optional, কিন্তু production self-service password recovery-এর জন্য required। Production hosting ও secret management deployment অনুযায়ী configure করতে হবে।

---

## 📁 প্রজেক্ট স্ট্রাকচার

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

## 🚀 লোকালে চালানো (৫ মিনিটে)

**১. Go ইনস্টল করুন** — https://go.dev/dl থেকে সর্বশেষ ভার্সন (1.22 বা তার বেশি)। চেক করুন:

```bash
go version
```

**২. ডিপেন্ডেন্সি নামান** (প্রথমবার একবার):

```bash
cd ticket-system
go mod tidy
```

এটা `go.sum` তৈরি করবে এবং নিচের প্যাকেজগুলো নামাবে:

| প্যাকেজ | কাজ |
|---|---|
| `github.com/gin-gonic/gin` | ওয়েব ফ্রেমওয়ার্ক |
| `gorm.io/gorm` | ORM |
| `gorm.io/driver/postgres` | Neon PostgreSQL |
| `github.com/glebarez/sqlite` | লোকাল SQLite (pure Go — gcc/CGO লাগে না) |
| `github.com/xuri/excelize/v2` | Excel পড়া |
| `gopkg.in/mail.v2` | SMTP ইমেইল |
| `github.com/joho/godotenv` | `.env` পড়া |

**৩. `.env` বানান:**

```bash
cp .env.example .env

```

On a fresh clone, run `go run . -sample-excel` to create the synthetic workbook before starting the app. The real employee workbook is intentionally not included.

শুধু টেস্ট করতে চাইলে কিছুই বদলাতে হবে না — `DATABASE_URL` কমেন্ট করা থাকলে লোকাল SQLite (`tickets.db`) ব্যবহার হবে, আর SMTP ঠিক না থাকলে টিকিট সেভ হবে কিন্তু মেইল যাবে না (লগে লেখা থাকবে)।

**৪. চালান:**

```bash
go run .
```

ব্রাউজারে খুলুন: **http://localhost:8080** — "Rah" লিখে দেখুন।

---

## 📊 employees.xlsx ফরম্যাট

স্যাম্পল ফাইল দেওয়া আছে। নিজে নতুন বানাতে চাইলে:

```bash
go run . -sample-excel      # employees.xlsx না থাকলে স্যাম্পল বানায়
```

নিয়ম:

- **শুধু প্রথম শিট** পড়া হয়, **প্রথম সারি header** (স্কিপ হয়)।
- কলাম: `A: Name | B: EmployeeID | C: Department | D: Email | E: Phone`
- **Phone কলাম Text ফরম্যাটে** রাখুন (Excel-এ কলাম সিলেক্ট → Format Cells → Text)। ভুলে সংখ্যা হয়ে গেলেও বাংলাদেশি মোবাইল নম্বরের শুরুর `0` অ্যাপ নিজে ফিরিয়ে আনে।
- একই নামে একাধিক জন থাকতে পারে — **EmployeeID আলাদা রাখুন**। UI-তে তালিকায় "একই নাম" ব্যাজ দেখিয়ে ID/বিভাগ দেখে বাছতে দেয়।
- বাংলা নামও চলে (যেমন `সাকিব হাসান`)।
- Excel সেভ করলেই অ্যাপ পরের সার্চে নতুন ডেটা নিয়ে নেয় — রিস্টার্ট লাগে না।

---

## 📧 Brevo SMTP সেটআপ (ফ্রি)

1. https://www.brevo.com এ ফ্রি অ্যাকাউন্ট খুলুন।
2. **Senders, Domains & Dedicated IPs → Senders** থেকে যে ইমেইল থেকে মেইল পাঠাবেন সেটা যোগ করে **verify** করুন। নিজের ডোমেইন থাকলে সেটা authenticate করলে মেইল spam-এ কম যায়।
3. **SMTP & API → SMTP** ট্যাবে যান:
   - **Login** (যেমন `8a1b2c001@smtp-brevo.com`) → `SMTP_USER`
   - **Generate a new SMTP key** → সেই key → `SMTP_PASS` (এটা API key নয়!)
4. `.env`-এ বসান:

```env
SMTP_HOST=smtp-relay.brevo.com
SMTP_PORT=587
SMTP_USER=8a1b2c001@smtp-brevo.com
SMTP_PASS=xsmtpsib-xxxxxxxx
SMTP_FROM=you@yourdomain.com      # ধাপ ২-এ verify করা ঠিকানা
SMTP_FROM_NAME=Auto Ticket System
```

> ⚠️ `SMTP_FROM` অবশ্যই verified sender হতে হবে। Brevo-র Login (`...@smtp-brevo.com`) দিয়ে মেইল পাঠানো যায় না।
>
> Brevo ফ্রি প্ল্যানে দৈনিক ইমেইলের একটা সীমা আছে (লেখার সময় দিনে ~৩০০টি) — সাধারণ অফিস ব্যবহারে যথেষ্ট।

---

## Groq AI Ticket Assistant

Ticket form-এর নিচের chat assistant কর্মীর নাম, সমস্যার বিবরণ এবং optional assignee বুঝে ticket তৈরি করে। Ticket সবসময় `pending` status-এ তৈরি হয়। নাম পুরোপুরি না মিললে assistant employee options দেখায়; একই নাম থাকলে ticket তৈরির আগে সঠিক employee বেছে নিতে হয়। Groq API key browser-এ যায় না; server থেকে API call করা হয়।

Groq console থেকে API key তৈরি করে local `.env` বা deployment secret-এ রাখুন:

```env
GROQ_API_KEY=your_rotated_groq_api_key
GROQ_MODEL=openai/gpt-oss-20b
```

পরিবর্তনের পর app restart করুন। API key কখনো GitHub-এ commit করবেন না। Key না থাকলে chat UI বন্ধ থাকবে; সাধারণ ticket form কাজ করবে।

---

## 🐘 Neon PostgreSQL সেটআপ (ফ্রি)

1. https://neon.tech এ ফ্রি অ্যাকাউন্ট খুলে নতুন **Project** বানান (Region: Singapore — বাংলাদেশ থেকে সবচেয়ে কাছে)।
2. Dashboard → **Connect** → connection string কপি করুন।
3. `.env`-এ বসান:

```env
DATABASE_URL=postgresql://user:pass@ep-xxx.ap-southeast-1.aws.neon.tech/neondb?sslmode=require
```

টেবিল (`tickets`) অ্যাপ চালু হলে নিজে থেকেই তৈরি হয় (versioned GORM migrations)। Neon-এর স্ট্রিং-এ `channel_binding=require` থাকলে অ্যাপ নিজেই সেটা বাদ দেয় — কিছু করতে হবে না।

---

## ☁️ Render-এ ডিপ্লয় (ফ্রি)

Do not commit the real `employees.xlsx` workbook to this public repository; it contains employee identifiers and contact details. Store it privately and set `EXCEL_PATH` in the deployment environment.

**২.** https://render.com → **New → Web Service** → রিপো সিলেক্ট করুন:

| সেটিং | মান |
|---|---|
| Runtime / Language | Go |
| Build Command | `go build -tags netgo -ldflags '-s -w' -o app` |
| Start Command | `./app` |
| Instance Type | Free |
| Health Check Path | `/healthz` (Advanced-এ) |

**৩. Environment Variables** যোগ করুন:

```
DATABASE_URL    = (Neon-এর connection string)
SMTP_HOST       = smtp-relay.brevo.com
SMTP_PORT       = 2525        ← গুরুত্বপূর্ণ! নিচে দেখুন
SMTP_USER       = (Brevo login)
SMTP_PASS       = (Brevo SMTP key)
SMTP_FROM       = (verified sender)
SMTP_FROM_NAME  = Auto Ticket System
APP_USER        = admin               ← initial administrator only
APP_PASS        = (শক্ত পাসওয়ার্ড)
GIN_MODE        = release
```

> 🚨 **Render free tier-এ SMTP port 25, 465, 587 ব্লক করা** (সেপ্টেম্বর ২০২৫ থেকে)। তাই Render-এ `SMTP_PORT=2525` দিন — Brevo এই পোর্ট সাপোর্ট করে, কোড বদলাতে হবে না। লোকালে 587 চলবে।

> `APP_USER` and `APP_PASS` are required to create the initial administrator in an empty database. Passwords are hashed and later managed from `/admin/users`.

**৪. Deploy** চাপুন। কয়েক মিনিট পর `https://your-app.onrender.com` লিংক পাবেন।

> 💤 Render free সার্ভিস ১৫ মিনিট কেউ ব্যবহার না করলে ঘুমিয়ে পড়ে — তখন প্রথম রিকোয়েস্টে ৩০-৬০ সেকেন্ড লাগতে পারে। ডেটা Neon-এ থাকে, তাই হারায় না। (লোকাল SQLite Render-এ ব্যবহার করবেন না — রিস্টার্টে মুছে যায়।)

Do not commit the real `employees.xlsx` workbook to this public repository; it contains employee identifiers and contact details. Store it privately and set `EXCEL_PATH` in the deployment environment.

---

## 🔌 API

| মেথড | পাথ | কাজ |
|---|---|---|
| GET | `/api/search?q=Rahim` | Excel থেকে খোঁজ (partial + case-insensitive, সর্বোচ্চ ৫টি) |
| POST | `/api/tickets` | টিকিট তৈরি — `{"name": "...", "status": "done" \| "pending", "employee_id": "ঐচ্ছিক", "problem": "...", "assigned_to": "ঐচ্ছিক"}` |
| PUT | `/api/tickets/:id/assignee` | টিকিট assign/update/clear — `{"assignee":"নাম"}` (খালি দিলে clear) |
| POST | `/api/tickets/:id/done` | পেন্ডিং → Done + ইমেইল (`:id` = DB id অথবা টিকিট নম্বর) |
| GET | `/api/tickets/:id` | একটি টিকিট (ইমেইল গেছে কিনা `email_sent_at` দেখে) |
| GET | `/api/tickets?status=pending&limit=50` | তালিকা (অ্যাডমিন) |
| GET | `/healthz` | হেলথ চেক |

**POST /api/tickets রেসপন্স কোড:** `201` তৈরি হয়েছে · `400` ভুল ইনপুট · `404` নাম মেলেনি · `409` একই নামে একাধিক জন (রেসপন্সে `matches` তালিকা থাকে — `employee_id` দিয়ে আবার পাঠান)

`problem` আবশ্যক (সর্বোচ্চ ২০০০ অক্ষর); `assigned_to` ঐচ্ছিক (সর্বোচ্চ ১০০ অক্ষর)।

`employee_id` দিলে সেটা দিয়েই নিখুঁতভাবে মেলানো হয়। UI সবসময় এটা পাঠায়, তাই একই নামের দুজন থাকলেও সঠিক জনের টিকিট হয়।

### curl দিয়ে টেস্ট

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

## ⚙️ কীভাবে কাজ করে

- **Ticket number:** `TKT-000001`, `TKT-000002`, … — assigned in increasing order by a database counter. Existing ticket numbers are retained.
- **ইমেইল:** শুধু `done` হলে, **DB-তে সেভ হওয়ার পরে**, goroutine-এ পাঠায় — API সাথে সাথে রেসপন্স দেয়। ব্যর্থ হলে ৩ বার চেষ্টা করে; তবুও না গেলে টিকিট সেভ থাকে, শুধু লগে এরর। সফল হলে `email_sent_at` আপডেট হয় আর UI-তে "📧 ইমেইল পাঠানো হয়েছে" দেখায়।
- **ডাবল ক্লিক নিরাপদ:** একই পেন্ডিং টিকিটে একসাথে একাধিকবার Done চাপলেও ইমেইল একবারই যায়।
- **পেন্ডিং তালিকা:** হোম পেজের নিচে "⏳ পেন্ডিং টিকিট" খুলে পরে যেকোনো সময় Done করা যায়।
- **বন্ধ হওয়ার সময়:** চলমান ইমেইলগুলো শেষ হওয়া পর্যন্ত অপেক্ষা করে (সর্বোচ্চ ২৫ সেকেন্ড)।

---

## 🛠️ সমস্যা সমাধান

| সমস্যা | সমাধান |
|---|---|
| `Excel পড়া যায়নি` | `employees.xlsx` প্রজেক্ট ফোল্ডারে আছে কিনা দেখুন, অথবা `go run . -sample-excel` |
| লোকালে ইমেইল যাচ্ছে না | লগ দেখুন। `535 Authentication failed` = SMTP_USER/SMTP_PASS ভুল (API key নয়, SMTP key দিন)। Sender verify করা আছে কিনা দেখুন। |
| Render-এ ইমেইলে `timeout` | `SMTP_PORT=2525` দিয়েছেন কিনা দেখুন |
| মেইল spam-এ যাচ্ছে | Brevo-তে নিজের ডোমেইন authenticate করুন (SPF/DKIM) |
| ফোন নম্বরের শুরুর 0 নেই | Phone কলাম Text ফরম্যাটে করুন |
| UI-তে বাংলা ফন্ট আসছে না | Font files ও Tailwind CSS local assets হিসেবে bundled; `/fonts/hind-siliguri/index.css` 200 দিচ্ছে কি না দেখুন, তারপর page refresh করুন |
| Neon কানেকশন এরর | স্ট্রিং-এ `sslmode=require` আছে কিনা দেখুন |

---

## 🔧 সব Environment Variable

| ভেরিয়েবল | ডিফল্ট | কাজ |
|---|---|---|
| `PORT` | `8080` | সার্ভার পোর্ট (Render নিজে দেয়) |
| `DATABASE_URL` | — | থাকলে PostgreSQL, না থাকলে SQLite |
| `SQLITE_PATH` | `tickets.db` | লোকাল SQLite ফাইল |
| `EXCEL_PATH` | `employees.xlsx` | Employee ফাইল |
| `SMTP_HOST` / `SMTP_PORT` | — / `587` | Brevo: `smtp-relay.brevo.com`, Render-এ `2525` |
| `SMTP_USER` / `SMTP_PASS` | — | Brevo login ও SMTP key |
| `SMTP_FROM` / `SMTP_FROM_NAME` | `SMTP_USER` / `Auto Ticket System` | প্রেরক |
| `GROQ_API_KEY` | — | Chat assistant-এর server-side Groq key |
| `GROQ_MODEL` | `openai/gpt-oss-20b` | Ticket তথ্য extraction model |
| `ATTACHMENT_DIR` | `attachments` | Uploaded ticket/task files; use persistent storage in production |
| `APP_USER` / `APP_PASS` | — | Initial administrator credentials, used only when the users table is empty |
| `SESSION_COOKIE_SECURE` | `false` locally | Set `true` when served over HTTPS; enables the Secure session cookies |
| `MFA_ENCRYPTION_KEY` | — | Required in production; 32-byte base64 key for encrypted authenticator secrets; keep it backed up |
| `EMAIL_WEBHOOK_SECRET` | — | Optional HMAC secret for signed inbound email-to-ticket webhook; use 32+ random characters |
| `SLA_BUSINESS_HOURS` | `false` | Count SLA target time only within the configured local work calendar |
| `SLA_BUSINESS_START` / `SLA_BUSINESS_END` | `09:00` / `17:00` | Local workday opening and closing time |
| `SLA_BUSINESS_DAYS` | `Mon,Tue,Wed,Thu,Fri` | Comma-separated local workdays; use three-letter weekday names |
| `SLA_HOLIDAYS` | — | Optional comma-separated local dates in `YYYY-MM-DD` format |
| `APP_TIMEZONE` | `Asia/Dhaka` | টিকিট নম্বরের তারিখ ও ইমেইলের সময় |
| `GIN_MODE` | `debug` | প্রোডাকশনে `release` |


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
- **Agent:** ticket and task operations.

Admins can deactivate accounts or change their role. Add a unique recovery email for each account in **Users & roles**. Users can change a password from `/account/security` or use **Forgot password?** on the sign-in page; email reset links expire after 30 minutes and revoke all active sessions. The final active administrator cannot be deactivated or demoted. The audit page at `/admin/audit` records each authenticated write request's actor, role, action, route, response code, IP address, browser, and time. It intentionally does not store request bodies or passwords. Sign-in uses database-backed sessions, CSRF tokens, a 20-attempt per-IP login limit, and optional TOTP authenticator MFA at `/account/security`. Set `SESSION_COOKIE_SECURE=true` behind HTTPS. Generate `MFA_ENCRYPTION_KEY` with `openssl rand -base64 32`, store it in a secret manager, and keep the same value for the lifetime of enrolled MFA accounts.

## Automatic work alerts

The background scanner runs every five minutes. It creates an in-app alert when an open ticket's SLA is within four hours or overdue, and when an open task is due within 24 hours or overdue. Task due dates are treated as the end of that date in `APP_TIMEZONE`. Alerts are saved once per user and work item, so repeated scans do not create duplicates. They appear from the bell on the ticket, task, and admin pages and can be marked read individually or all at once.

Admins and managers receive all alerts. An agent receives alerts assigned to an account whose username or display name matches the assignee; unassigned work or unmatched assignees are sent to all active agents. These are in-app alerts; SMTP and browser push are not required.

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
