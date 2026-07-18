# Project trendmerch-api

TrendMerch backend API: Bangladesh-focused social-commerce for ready-stock and preorder T-shirts. Go modular monolith over PostgreSQL.

Money is stored as integer **BDT poisha**. Ready-stock inventory uses location-aware ledgers; order, delivery, and payment are separate lifecycles. Domain language is in [CONTEXT.md](CONTEXT.md).

## Engineering Guidelines

This project follows a domain-driven modular monolith architecture with clean repository seams. Read [docs/architecture-guidelines.md](docs/architecture-guidelines.md) before adding new modules, repositories, handlers, or workflows.

Key decision records: [docs/adr/](docs/adr/). Ready-stock completion rules: [docs/specs/ready-stock-lifecycle.md](docs/specs/ready-stock-lifecycle.md). Schema: [docs/database-schema.md](docs/database-schema.md).

## Getting Started

These instructions will get you a copy of the project up and running on your local machine for development and testing purposes. See deployment for notes on how to deploy the project on a live system.

## Configuration

Application configuration is loaded once at startup from `internal/config`. Local development can use a `.env` file; production and Docker deployments should provide normal environment variables. Missing `.env` files are ignored.

Create a local `.env` from the example file:

```bash
cp .env.example .env
```

`JWT_SECRET` is required. Optional values fall back to the defaults shown in `.env.example`; invalid explicit integer or duration values fail startup.

`DATABASE_URL` can be used as a full PostgreSQL connection string override. When it is empty, the app builds the connection string from the `TRENDMERCH_DB_*` variables.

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
