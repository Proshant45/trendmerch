# TrendMerch low-cost deployment assessment

This is the initial options assessment. The selected Heroku + Vercel + Supabase setup and implemented deployment behavior are documented in [the deployment runbook](../deployment.md).

Checked 1 November 2026 against API commit `92d853d` and web commit `ff2da4a`. This is a source/configuration assessment, not a deployed acceptance test. No hosting accounts, student-credit balance, existing production database, or DNS records were inspected.

## Recommendation and budget

The proposed Supabase + Vercel + Heroku architecture fits the application. Use Supabase as PostgreSQL only, retain the Go API's authentication and business rules, and retain Cloudflare R2 for images. There is no need to adopt Supabase Auth or rewrite the API.

Vercel Hobby is restricted to personal non-commercial use. A live merchandise store should budget for Pro, starting at $20/month for the platform with one deploying seat and included usage credit; additional seats/usage can add cost. Sources: [Hobby restrictions](https://vercel.com/docs/plans/hobby), [Pro pricing](https://vercel.com/docs/plans/pro-plan).

| Initial small deployment | Gross monthly hosting | With full unused $13/month Heroku student credit |
| --- | ---: | ---: |
| Supabase Free + Vercel Pro + one Heroku Basic API | $27 | About $20 |
| Supabase Free + two Heroku Basic apps, web and API | $14 | About $1 |

These estimates exclude domains, tax, excess usage, optional services, and release/one-off dyno charges. Basic costs $7/month per dyno. Heroku's student offer is up to $13/month for 24 months, does not roll over, and is account-wide; other eligible Heroku usage also consumes it. Actual credit eligibility, activation and expiry must be checked in billing. Sources: [Heroku pricing](https://www.heroku.com/pricing), [student program](https://help.heroku.com/Z3RHNRHD/how-does-the-heroku-for-github-students-program-work).

For the lowest initial bill, deploy both applications on separate Basic dynos. For managed frontend delivery and previews, choose Vercel Pro for the web. Both paths need a launch smoke test and memory/latency observation; the prices do not establish capacity.

## What the repositories already support

| Component | Evidence in current source | Implication |
| --- | --- | --- |
| Database | `internal/config/config.go`, `internal/database/database.go`: `DATABASE_URL` override, GORM/pgx, configurable pool | Managed PostgreSQL can replace Compose PostgreSQL through configuration. |
| API HTTP process | `internal/server/server.go`: binds `:<PORT>`; graceful SIGTERM shutdown in `cmd/api/main.go` | Already matches Heroku's dynamic port requirement. |
| API image | `Dockerfile`: app binary, Goose and migrations, CA certificates | Can reuse the existing image for a Cedar container deployment after adding release configuration. |
| Background jobs | `cmd/api/main.go`: drop windows, production substitutions, notices and reservation expiry run in API process | Start with one always-on API dyno; no separate worker dyno or Redis is required by this setup. |
| Web | Next.js 16.2.11 / React 19.2.4, server cookies, server actions, route handlers and ISR; standalone Docker output | Fits Vercel or persistent Node hosting. A static-only upload would lose required features. |
| Images | `internal/storage/r2.go`, ADR 0003 | Keep browser-to-R2 signed uploads; do not store uploads on dyno disks. |
| CI/CD | API `.github/workflows/go-test.yml`; web `.github/workflows/ci.yml` | Both currently deploy to a VPS over SSH on `main`; hosting migration must replace/disable those deployment jobs. |

Heroku Eco sleeps after 30 minutes without web traffic. That would pause the API's timer-based jobs even if its database has work due. Use Basic for the live API. Source: [Eco dyno behavior](https://devcenter.heroku.com/articles/eco-dyno-hours).

## Supabase setup

1. Create a dedicated project. Select a region close to the chosen API region; do not optimize only for the frontend's location.
2. Disable the Supabase Data API because all database access belongs behind the Go API. The migrations create business tables in `public` without a Supabase RLS policy model. Keeping default Data API exposure could bypass application authorization, depending on project grants. Source: [securing the Data API](https://supabase.com/docs/guides/api/securing-your-api).
3. Copy the **Session pooler** connection URL from the Connect dialog, port **5432**, for the persistent API. Use `sslmode=require` at minimum. Do not guess the pooler hostname or use the local database name; Supabase typically uses database `postgres` and a project-qualified pooler username. Percent-encode reserved password characters.
4. Avoid the shared transaction pooler on port 6543 with the unchanged GORM/pgx setup: it does not support prepared statements. The free direct endpoint is IPv6; the shared session pooler provides IPv4 connectivity. Source: [connection modes and SSL](https://supabase.com/docs/guides/database/connecting-to-postgres).
5. Start with `DB_MAX_OPEN_CONNS=5`, `DB_MAX_IDLE_CONNS=2`, `DB_CONN_MAX_LIFETIME=30m`, `DB_CONN_MAX_IDLE_TIME=5m`. These are conservative initial settings, not measured tuning; reserve capacity for migration/admin connections.
6. Rehearse Goose migrations `0001` through `0007` on an empty disposable project. The SQL uses `btree_gist`, `pg_trgm`, and unqualified operator classes/functions. Both extensions are available, but check their actual schema/ownership and the connection search path before migration. `CREATE EXTENSION IF NOT EXISTS ... WITH SCHEMA public` will not relocate a pre-existing extension. Source: [Supabase extensions](https://supabase.com/docs/guides/database/extensions).
7. Use a direct connection for migrations/backups where IPv6 is available; if running from an IPv4-only release environment, validate the session-pooler path first. Do not use transaction pooling for these operations.

Free includes a 500 MB database and 5 GB egress. Low-activity free projects can pause after a week. Maintain independent database backups and test restoration; Free is a reasonable initial budget choice with these operational limits, not an availability guarantee. Sources: [Supabase pricing](https://supabase.com/pricing), [backups](https://supabase.com/docs/guides/platform/backups).

The baseline migration's **Down** section drops the entire `public` schema with CASCADE. Do not use a baseline rollback/reset on a Supabase project; it can remove shared schema objects. Apply forward migrations and retain tested backups. If existing TrendMerch records must move, plan a separate export/import and cutover; fresh migrations alone do not transfer them.

## Heroku API setup

Target **Cedar Common Runtime** for the Basic/container path. Add `heroku.yml` to build the existing Dockerfile, run `/app/main` as the web process, and execute Goose in the release phase before promoting a new version. Docker Compose is not the Heroku deployment descriptor. Source: [Docker builds with heroku.yml](https://devcenter.heroku.com/articles/build-docker-images-heroku-yml).

The intended release command is:

```sh
goose -dir /app/db/migrations postgres "$DATABASE_URL" up
```

Use migration credentials with DDL rights for the release and a restricted runtime database role where practical. A failed migration should fail the release. Validate this behavior before enabling automatic production deployments.

Production configuration, using real secrets and URLs in the hosting settings:

```dotenv
APP_ENV=production
GIN_MODE=release
DATABASE_URL=<Supabase-session-pooler-URL-with-sslmode=require>
DB_MAX_OPEN_CONNS=5
DB_MAX_IDLE_CONNS=2
DB_CONN_MAX_LIFETIME=30m
DB_CONN_MAX_IDLE_TIME=5m
CORS_ALLOWED_ORIGINS=https://<store-domain>,https://www.<store-domain>
JWT_SECRET=<long-random-secret>
OTP_PEPPER=<different-long-random-secret>
SMS_OTP_ENABLED=false
SMTP_HOST=<provider-host>
SMTP_PORT=587
SMTP_USERNAME=<provider-username>
SMTP_PASSWORD=<provider-password>
SMTP_FROM_ADDRESS=auth@<verified-email-domain>
SMTP_FROM_NAME=TrendMerch
SMTP_TLS_MODE=starttls
PATHAO_ENABLED=false
```

Let Heroku supply `PORT`. Configure the existing `R2_*` variables as shown in `.env.example`; configure optional Sentry separately. Enable Pathao only after production courier credentials, webhook and token-encryption settings are ready.

Production startup requires SMTP credentials and TLS even when initially using only guest checkout/admin features. Phone OTP is rejected in production until a real sender is implemented. Resend SMTP fits the existing sender without a new SDK: `smtp.resend.com`, port 587 STARTTLS, username `resend`, API key as password, verified sender domain. Free transactional allowance is 100 emails/day and 3,000/month. Sources: [SMTP setup](https://resend.com/docs/send-with-smtp), [quotas](https://resend.com/docs/knowledge-base/account-quotas-and-limits).

## Web setup on Vercel

Import `trendmerch-web` as a Next.js project, use Node 22 to match the existing build, and build with `npm run build`. Set these before the first build:

```dotenv
NEXT_PUBLIC_API_BASE_URL=https://<actual-heroku-api-hostname>
API_BASE_URL=https://<actual-heroku-api-hostname>
NEXT_PUBLIC_SITE_URL=https://<store-domain>
```

Use the API's real HTTPS hostname in both URL settings. The current `lib/api/client.ts` prefers `NEXT_PUBLIC_API_BASE_URL` even on the server, so a different private `API_BASE_URL` would not override it. It appends `/v1` automatically.

`NEXT_PUBLIC_SITE_URL` must be an HTTPS origin for production builds. Public environment values are baked into browser bundles; rebuild after changing them. Do not copy the Compose example's `http://app:8080` onto Vercel. The frontend does not need database credentials or Supabase service keys.

Session cookies are HTTP-only on the frontend origin; server code forwards JWTs to the API. This does not require shared cookie domains between Vercel and Heroku. Add exact frontend origins to API CORS and R2 upload CORS. Use isolated preview configuration so preview builds do not unintentionally modify production data.

## Cheaper alternative: Heroku web as well

The web already has a standalone Node Docker image. Put it in a second Cedar Basic app, passing the two `NEXT_PUBLIC_*` build arguments explicitly when building the image; runtime config alone cannot change those baked values. Run the standalone `server.js` with Heroku's supplied port. Alternatively, prepare a Node buildpack deployment with an explicit Node version and a start command appropriate to the selected output mode.

Use the same public HTTPS API/site settings as the Vercel path. The Compose-only private network and container hostname will not connect separate Heroku apps. Test image optimization, filesystem permissions for disposable caches, and memory consumption on the target dyno. Source: [Heroku container runtime](https://devcenter.heroku.com/articles/container-registry-and-runtime). The installed Next.js guide at `trendmerch-web/node_modules/next/dist/docs/01-app/01-getting-started/17-deploying.md` documents full feature support for persistent Node/Docker hosting.

## Image storage and launch acceptance

Keep R2 Standard: the monthly free allowance includes 10 GB-month storage, 1 million Class A operations and 10 million Class B operations, with no R2 egress charge. Configure bucket upload CORS and the public media domain; tighten `next.config.ts` image remote patterns to that hostname. Source: [R2 pricing](https://developers.cloudflare.com/r2/pricing/).

Before launch:

- Replace the VPS deployment jobs, retain existing CI checks, and prevent deployment before checks pass.
- Bootstrap real staff credentials; `cmd/seed` currently creates fixed development accounts. It is not a production bootstrap command as written.
- Check database readiness, not only the HTTP status: `/health` currently returns 200 even when its JSON says `status=down`. Adjust readiness behavior or make the deployment check parse it.
- Verify admin login; product create/upload/display; guest checkout and tracking; account registration/reset email; stock/payment changes; document downloads; and a timed drop transition.
- Confirm DB/R2 persistence across dyno restart, a failed migration blocking release, and backup restoration.
- Inspect memory, API latency, image traffic and provider billing after real traffic starts.

No application code, CI configuration, remote services or infrastructure were changed by this assessment.
