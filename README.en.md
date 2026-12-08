# OPS — On-Call Duty & Incident Management Platform

<p>
  <a href="https://github.com/alxeva/ops/releases"><img src="https://img.shields.io/github/v/release/alxeva/ops?color=2f6fed" alt="release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue" alt="license"></a>
  <img src="https://img.shields.io/badge/Go-1.23-00ADD8?logo=go&logoColor=white" alt="go">
  <img src="https://img.shields.io/badge/Vue-3-42b883?logo=vuedotjs&logoColor=white" alt="vue">
  <img src="https://img.shields.io/badge/Docker-ghcr.io%2Falxeva%2Fops-2496ED?logo=docker&logoColor=white" alt="docker">
  <a href="https://github.com/alxeva/ops/stargazers"><img src="https://img.shields.io/github/stars/alxeva/ops?style=social" alt="stars"></a>
</p>

> [简体中文](README.md) | English

**One self-hosted platform for who is on call, whether inspections happened, how incidents close, and how performance is scored.** Built for 10–100 person ops/SRE teams that want to replace spreadsheets, chat scrollback and manual monthly reports.

- **On-call scheduling**: daily/weekly repeats, skip weekends and holidays, temporary adjustments, leave and handover linkage
- **Inspection tasks**: template-driven daily generation, idempotent dedupe, historical backfill with automatic recalculation
- **Incident lifecycle**: response → follow-up → root cause → reassignment → reopen, with SLA and response-time metrics
- **KPI review**: monthly/quarterly/yearly settlement, configurable weights, versioned measurement calibers
- **Daily reports & reconciliation**: materialized by project/person, 120-day automatic reconciliation

Stack: Go 1.23 (Gin + sqlx) + Vue 3 (Element Plus + ECharts), MySQL 8 / PostgreSQL 14+, deploy as a single binary or with Docker.

## Quick Start

```bash
git clone https://github.com/alxeva/ops.git && cd ops
cp .env.example .env   # set JWT_SECRET (openssl rand -hex 24), MYSQL_PASSWORD, MYSQL_ROOT_PASSWORD
docker compose up -d --build
```

Open `http://localhost:8080` and sign in with `admin / admin123` — **change the password immediately**.

## Live Demo

- **Demo URL**: [https://ops-nmcr.onrender.com](https://ops-nmcr.onrender.com)
- **Admin account**: `admin` / `admin123` (seeded demo data, not for production)
- UI language can be switched from the top bar (简体中文 / English / 日本語 / 한국어 / Español)
- The free hosting instance sleeps after 15 minutes of inactivity; the first visit may take about 1 minute of cold start

## Screenshots

| On-call dashboard | Shift scheduling |
| --- | --- |
| ![Dashboard](docs/screenshots/dashboard.png) | ![Scheduling](docs/screenshots/schedule.png) |

| Incident list | Incident detail |
| --- | --- |
| ![Incidents](docs/screenshots/incidents.png) | ![Incident detail](docs/screenshots/incident-detail.png) |

| Projects | Improvement items |
| --- | --- |
| ![Projects](docs/screenshots/projects.png) | ![Improvements](docs/screenshots/improvements.png) |

| Task center | Knowledge base |
| --- | --- |
| ![Tasks](docs/screenshots/tasks.png) | ![Knowledge](docs/screenshots/knowledge.png) |

| KPI review | Statistics |
| --- | --- |
| ![KPI](docs/screenshots/kpi.png) | ![Statistics](docs/screenshots/statistic.png) |

| Approvals | Background jobs |
| --- | --- |
| ![Approvals](docs/screenshots/approvals.png) | ![Jobs](docs/screenshots/jobs.png) |

## Why OPS

| Capability | Spreadsheets | Alerting platforms | PagerDuty-style SaaS | OPS |
| --- | :---: | :---: | :---: | :---: |
| On-call scheduling & handover | Manual | Partial | Yes | Yes |
| Inspections & missed-inspection stats | Manual | No | No | Yes |
| Full incident lifecycle | Manual | Partial | Yes | Yes |
| KPI review with versioned calibers | Manual | No | No | Yes |
| Self-hosted / offline intranet | Yes | Yes | No | Yes |
| Chinese UI & server-side messages | Yes | Varies | No | Yes |

> The comparison reflects each product's public positioning, not a benchmark. If you only need alert routing and observability, a dedicated monitoring stack fits better; OPS focuses on the team loop of on-call + inspection + incident + review.

## Features

- **Shift Scheduling**: shift plans (repeat every x days / x weeks, skip weekends & holidays), temporary adjustments, leave and handover linkage; on-duty records materialized on schedule + refreshed every 5 minutes
- **Inspection Tasks**: template-driven daily generation, idempotent via `dedupe_key`; backfilling historical dates automatically triggers statistics recalculation
- **Incident Management**: full incident lifecycle (response, follow-up, root cause, reassignment, handover, reopen), response-time and SLA statistics
- **Improvement Items**: submission, assignment, progress logs, review rewards — all factored into KPI
- **KPI Review**: monthly/quarterly/yearly settlement; configurable weights for task completion, missed inspections, response rate, attendance rate, etc.; improvement bonus points; versioned measurement calibers
- **Daily Reports & Reconciliation**: daily reports materialized by "all / project / person" dimensions; scheduled reconciliation over the past 120 days + incremental recalculation of dirty ranges triggered by business changes
- **Background Job Scheduling**: business-date-based scheduled jobs (T+1 settlement, reconciliation, cleanup) with distributed locks + lease renewal, automatic retries, self-healing catch-up for missed runs, and visible execution records with attempt details
- **Dashboard**: on-call desk, trends, attribution analysis, KPI details and trends
- **Alert Ingestion**: Webhook + JWT-signed tokens, automatic ticket creation
- **i18n**: UI and backend error messages in 简体中文 / English / 日本語 / 한국어 / Español, one-click switching in the top bar

## Tech Stack

| Layer | Choice |
|---|---|
| Backend | Go 1.23, Gin, sqlx, golang.org/x/crypto (bcrypt), robfig/cron |
| Frontend | Vue 3, TypeScript, Vite, Element Plus, ECharts, Pinia, dayjs |
| Database | MySQL 8 or PostgreSQL 14+ |
| Deployment | Single binary (backend serves the built frontend) or Docker / Kubernetes |

## Docker Quick Start

A prebuilt image is published (`ghcr.io/alxeva/ops:latest`, amd64/arm64) — no local build required:

```bash
# 1. Create a container network (containers reach each other by name)
docker network create ops-net

# 2. Start MySQL (skip if you already have one; replace the example passwords)
docker run -d --name ops-mysql --network ops-net \
  -e MYSQL_ROOT_PASSWORD=replace-root-password \
  -e MYSQL_DATABASE=ops -e MYSQL_USER=ops -e MYSQL_PASSWORD=replace-app-password \
  -v ops-mysql-data:/var/lib/mysql \
  --restart unless-stopped mysql:8.4 \
  --character-set-server=utf8mb4 --collation-server=utf8mb4_unicode_ci

# 3. Start OPS (generate the JWT secret with `openssl rand -hex 24`)
docker run -d --name ops-app --network ops-net -p 8080:8080 \
  -e OPS_DATABASE_DRIVER=mysql \
  -e OPS_DATABASE_DSN="ops:replace-app-password@tcp(ops-mysql:3306)/ops?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true" \
  -e OPS_AUTH_JWT_SECRET=replace-with-openssl-generated-secret \
  -v ops-data:/app/server/data -v ops-logs:/app/server/logs \
  --restart unless-stopped ghcr.io/alxeva/ops:latest
```

Then open `http://localhost:8080` and sign in with `admin / admin123` — **change the password immediately**. Data is persisted in named volumes; `docker rm` keeps it (use `docker volume rm` to wipe).

> Prefer PostgreSQL: swap step 2 for `postgres:16` (`-e POSTGRES_DB=ops -e POSTGRES_USER=ops -e POSTGRES_PASSWORD=...`), and step 3 for `-e OPS_DATABASE_DRIVER=postgres -e OPS_DATABASE_DSN="postgres://ops:password@ops-postgres:5432/ops?sslmode=disable"`.

## Quick Start

### 1. Prepare the Database

Either MySQL or PostgreSQL. Create an empty database (e.g. `ops`). On startup, the service automatically runs the migration scripts under `server/migrations` and writes seed data.

### 2. Configure and Start the Backend

```bash
cd server
cp configs/config.example.yaml configs/config.yaml
# Edit configs/config.yaml: fill in the database connection and jwt-secret (generate with `openssl rand -hex 24`)
go run ./cmd/api
```

Default administrator: `admin / admin123`. **Change the password immediately after first sign-in.**

### 3. Start the Frontend (Development Mode)

```bash
cd web
npm ci
npm run dev   # http://localhost:5173, /api is proxied to 127.0.0.1:8080
```

### 4. Production Deployment

```bash
# Single machine (Windows/Linux): build a single binary; the backend serves the frontend build output
cd server && npm --prefix ../web run build
go build -trimpath -ldflags="-s -w" -o ops ./cmd/api

# Docker Compose one-command deployment (app + MySQL 8, with volumes and health checks)
cp .env.example .env   # set JWT_SECRET (generate with `openssl rand -hex 24`) and MySQL passwords
docker compose up -d --build

# Docker (build the image only; frontend build + backend compile in the same image)
docker build -t ops:latest .

# Linux server: cross-compile a single binary and package it (amd64 by default, arm64 optional)
./build-linux.sh
# Output build/ops-linux-amd64.tar.gz: upload, extract, fill in server/configs/config.yaml,
# then start with `cd server && ./ops`
```

> For local builds on Windows, use [build-local.ps1](build-local.ps1).

See the example manifests in `docker/` for Kubernetes deployment.

## Project Structure

```
server/                 Go backend
  cmd/api/              Entry point
  internal/
    handler/            HTTP API layer
    service/            Business logic (settlement, scheduling, KPI, etc.)
    repository/         Data access
    query/              Read-only reporting queries
    scheduler/          Background job scheduling, distributed locks, self-healing
    domain/             Entities and enums
    pkg/                Foundation libraries (dateutil, dbx, auth, etc.)
  migrations/           MySQL / PostgreSQL migration scripts (versioned, auto-applied)
web/                    Vue 3 frontend
docker/                 Kubernetes deployment examples
```

## Configuration

The service looks for its config file at a fixed path (`configs/config.yaml` in the working directory or next to the executable); any option can be overridden via command-line flags (`--db-dsn`, `--jwt-secret`, `--log-level`, etc.). See [`server/configs/config.example.yaml`](server/configs/config.example.yaml) for all fields.

Precedence: command-line flags > `OPS_`-prefixed environment variables (e.g. `OPS_DATABASE_DSN`) > config file > defaults. The Docker image ships database-related env var defaults (see the `ENV` section of the Dockerfile), overridable at runtime with `-e`; the config file can be omitted in container/cloud deployments.

> Real configs contain database credentials and signing secrets. They are excluded by `.gitignore` — never commit them.

## Internationalization

The frontend uses vue-i18n; locale files live in `web/src/i18n/locales/groups/` (grouped by business domain, one file per language). The UI defaults to the browser language, can be switched manually from the top bar, and the choice is persisted to localStorage.

Backend error messages are returned in the language indicated by the `X-Language` header (falling back to `Accept-Language`). Translation catalogs live in `server/internal/pkg/i18n/catalog/`, keyed by the Chinese source text.

## Background Jobs

| Job | Schedule | Description |
|---|---|---|
| On-duty materialization | Daily 00:05 | Materialize the day's on-duty records |
| On-duty refresh | Every 5 minutes | High-frequency recalculation of today's on-duty status |
| Task generation | Daily 01:10 | Generate the day's inspection tasks from templates |
| Daily report settlement | Daily 03:00 | Settle yesterday's daily report (T+1) |
| Statistics reconciliation | Daily 03:00 | Recalculate the trailing 120-day window as a safety net |
| KPI settlement | With daily catch-up | Current month + previous month |
| Cleanup | Daily 04:00 | Expired execution records, locks and dirty ranges |
| Self-healing | Daily 05:00 + every startup | Detect missed shifts and backfill them |

Execution records (including every attempt, error and stack trace) can be viewed and re-run on the "Background Jobs" page.

## License

[MIT](LICENSE)

## Support This Project

If OPS helps your team, consider buying the author a coffee ☕

<p align="center">
  <img src="docs/sponsor/alipay-label.jpg" alt="Alipay" width="240" />
&nbsp;&nbsp;&nbsp;&nbsp;
  <img src="docs/sponsor/wechat-label.jpg" alt="WeChat Pay" width="240" />
</p>
