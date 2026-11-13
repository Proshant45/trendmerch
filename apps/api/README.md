# TrendMerch API

This Go module lives in `apps/api` in the [TrendMerch monorepo](../../README.md).
Run the commands below from this directory; root Make targets coordinate both apps.

TrendMerch backend API: Bangladesh-focused social-commerce for ready-stock and preorder T-shirts. Go modular monolith over PostgreSQL.

Money is stored as integer **BDT poisha**. Ready-stock inventory uses location-aware ledgers; order, delivery, and payment are separate lifecycles. Domain language is in [CONTEXT.md](CONTEXT.md).

## Engineering Guidelines

This project follows a domain-driven modular monolith architecture with clean repository seams. Read [docs/architecture-guidelines.md](docs/architecture-guidelines.md) before adding new modules, repositories, handlers, or workflows.

Key decision records: [docs/adr/](docs/adr/). Ready-stock completion rules: [docs/specs/ready-stock-lifecycle.md](docs/specs/ready-stock-lifecycle.md). Schema: [docs/database-schema.md](docs/database-schema.md).

## Deployment

The hosted setup uses Heroku for the API, Supabase for PostgreSQL and Vercel for the web. Follow [the deployment runbook](docs/deployment.md) and [Heroku environment reference](.env.heroku.example). The Docker image includes automatic release migrations and a first-admin bootstrap command. GitHub Actions runs checks; the hosting providers' Git integrations own deployments.

## Getting Started

These instructions will get you a copy of the project up and running on your local machine for development and testing purposes. See deployment for notes on how to deploy the project on a live system.

## Configuration

Application configuration is loaded once at startup from `internal/config`. Local development can use a `.env` file; production and Docker deployments should provide normal environment variables. Missing `.env` files are ignored.

Create a local `.env` from the example file:

```bash
cp .env.example .env
```

`JWT_SECRET` is required. Customer email authentication uses a separate `OTP_PEPPER` and synchronous SMTP configuration. Production startup fails unless `SMTP_HOST`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM_ADDRESS`, `OTP_PEPPER`, and an encrypted `SMTP_TLS_MODE` (`starttls` or `implicit`) are set. `SMS_OTP_ENABLED` controls whether phone OTP endpoints are available and whether the storefront advertises phone login. It defaults to disabled; the current console sender is development-only, so production rejects attempts to enable phone OTP until a real SMS sender is wired. Optional values fall back to the defaults shown in `.env.example`; invalid explicit boolean, integer, or duration values fail startup.

`docker-compose.yml` is production-safe and uses the SMTP settings from `.env`; it does not start or target Mailpit. `make docker-run` adds `docker-compose.local.yml`, which starts Mailpit and routes the local app to it. Mailpit's SMTP and UI ports default to `1025` and `8025` and can be changed with `MAILPIT_SMTP_PORT` and `MAILPIT_UI_PORT`.

`DATABASE_URL` can be used as a full PostgreSQL connection string override. When it is empty, the app builds the connection string from the `TRENDMERCH_DB_*` variables.

Sentry error monitoring, structured logs, application metrics, and tracing are enabled when `SENTRY_DSN` is set. `SENTRY_ENVIRONMENT` defaults to `APP_ENV` (or `local`), and `SENTRY_RELEASE` can identify the deployed build. `SENTRY_TRACES_SAMPLE_RATE` defaults to `0.1`; tune it between `0` and `1` for each environment. The `SENTRY_ENABLE_TRACING`, `SENTRY_ENABLE_LOGS`, and `SENTRY_ENABLE_METRICS` switches default to `true`. Gin panics are reported with request context before Gin returns its normal HTTP 500 response, HTTP request counts and durations are emitted with low-cardinality route attributes, and queued telemetry is flushed during graceful shutdown. Local JSON logs are preserved; sensitive OTP and destination attributes are excluded from Sentry logs.

Product image upload URLs use Cloudflare R2 when these variables are configured:

| Variable | Purpose |
|---|---|
| `R2_ACCOUNT_ID` | Cloudflare account ID; used to derive `R2_ENDPOINT_URL` when the endpoint is omitted. |
| `R2_ENDPOINT_URL` | S3-compatible R2 endpoint override. |
| `R2_ACCESS_KEY_ID` | R2 access key ID. |
| `R2_SECRET_ACCESS_KEY` | R2 secret access key. |
| `R2_BUCKET` | R2 bucket for product images. |
| `R2_PUBLIC_BASE_URL` | Public CDN/custom-domain base URL used in catalog image metadata. |
| `R2_REGION` | S3 signing region; defaults to `auto`. |
| `R2_PRESIGN_TTL` | Signed upload URL lifetime; defaults to `15m`. |

If R2 is not configured, the API still starts, but `POST /v1/admin/products/:id/images/upload-url` returns service unavailable.

Pathao courier booking is disabled by default. Configure the `PATHAO_*` values in `.env.example`, populate variant shipping weights, apply migrations, and then set `PATHAO_ENABLED=true`. Access and refresh tokens are encrypted in PostgreSQL when `PATHAO_TOKEN_ENCRYPTION_KEY` is configured; production deployments should always provide it.

### Money and ready-stock notes

- All money fields are **poisha** (৳1 = 100). Order totals apply nearest-taka half-up settlement and store `rounding_adjustment`.
- Admin stock/money commands expect an `Idempotency-Key` header.
- Named admin permissions: `catalog.manage`, `inventory.adjust`, `orders.manage`, `payments.manage` (seeded by role on user create / migration 0019).
- Ready-stock admin lifecycle (requires permissions + JWT): confirm, cancel, dispatch, deliver, payments, refunds, returns under `/v1/admin/...`.
- Inventory: `POST /v1/admin/inventory/adjustments`, `GET /v1/admin/inventory/reconciliation`, `GET /v1/admin/inventory/variants`.
- Catalog options: `PUT /v1/admin/products/:id/options`; merchandising: `PUT /v1/admin/variants/:id/merchandising`.

## MakeFile

Run build make command with tests
```bash
make all
```

Build the application
```bash
make build
```

Run the application
```bash
make run
```

Seed local admin users after database migrations have been applied:
```bash
make seed
```

The local seed command creates missing users only and leaves existing rows unchanged:

| Email | Password | Role |
|---|---|---|
| `admin@example.com` | `SecurePass123` | `admin` |
| `manager@example.com` | `SecurePass123` | `manager` |

Create DB container
```bash
make docker-run
```

Shutdown DB Container
```bash
make docker-down
```

Run the PostgreSQL integration suite with Testcontainers (requires Docker and sets `RUN_INTEGRATION=1`):
```bash
make itest
```

Live reload the application:
```bash
make watch
```

Run the Docker-free test suite (no PostgreSQL container is started):
```bash
make test
```

Clean up binary from the last build:
```bash
make clean
```
Apply the database baseline and subsequent migrations with Goose:
```bash
goose -dir db/migrations postgres "postgres://trendmerch:password1234@localhost:5433/trendmerch?sslmode=disable" up
```

Create migrations through the repository generator:

```bash
make migration name=add_order_notes
```

`0001_baseline.sql` is the post-reset production baseline. The generator creates `0002` next and then increments from the highest migration present. The retired pre-reset chain remains available in Git history only. See [db/migrations/README.md](db/migrations/README.md) for the migration contract.
