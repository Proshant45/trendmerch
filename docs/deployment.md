# Heroku API + Supabase PostgreSQL + Vercel web

This is the deployment runbook for the current two-repository setup. The web repository is now [Proshant45/trendmerch-web](https://github.com/Proshant45/trendmerch-web). There is no monorepo conversion in this change.

The API image contains the server, pinned Goose CLI, forward migrations, and a first-admin command. `heroku.yml` builds that image, runs `/app/bin/migrate` during release, then starts `/app/main`. Database migration failure blocks promotion. Both GitHub workflows retain their checks; deployment is handled by each hosting provider's Git integration instead of SSH to a VPS.

## 1. Create the Supabase database

1. In Supabase, create a Free organization/project dedicated to TrendMerch. Store the database password securely.
2. Choose a region close to the Heroku API. For example, a Heroku US app and a nearby US database avoid a transatlantic database round trip. Pick the API and database regions together.
3. In the project's Data API integration settings, turn **Enable Data API** off. The application accesses PostgreSQL exclusively through Go; existing JWT authentication stays in place. Do this before importing the business tables.
4. Click **Connect → Session pooler**, port **5432**. Copy the actual URI, including its project-qualified username and pooler hostname. Replace the password placeholder with the percent-encoded database password.
5. Add the query parameters `sslmode=require&search_path=public,extensions`. Preserve any existing query parameters by joining them with `&`, rather than adding a second `?`. For certificate identity verification, provision the supplied CA and use `sslmode=verify-full&sslrootcert=/path/to/ca.crt` instead.

The shape of the URL is:

```text
postgresql://postgres.PROJECT_REF:ENCODED_PASSWORD@ACTUAL_POOLER_HOST:5432/postgres?sslmode=require&search_path=public,extensions
```

Do not use the shared transaction pooler on port 6543 with the unchanged GORM/pgx setup. The free direct endpoint uses IPv6, so session pooling is the initial connection method for an IPv4 Heroku runtime. Sources: [connection modes](https://supabase.com/docs/guides/database/connecting-to-postgres), [disabling the Data API](https://supabase.com/docs/guides/api/securing-your-api#disable-the-data-api).

### Check extension compatibility before first release

The migrations create `btree_gist` and `pg_trgm` if absent. Avoid manually enabling them through the Dashboard first: the baseline also comments on `btree_gist`, which requires ownership. Check an existing project's installation with the SQL Editor:

```sql
SELECT e.extname, n.nspname AS schema_name,
       pg_get_userbyid(e.extowner) AS owner
FROM pg_extension e
JOIN pg_namespace n ON n.oid = e.extnamespace
WHERE e.extname IN ('btree_gist', 'pg_trgm');
```

The connection's `public,extensions` search path supports the common extension schema placement. On an existing project with a differently owned extension, rehearse the baseline and resolve any ownership error before deployment. Do not drop shared extensions or edit an already applied migration to work around it.

Use an empty dedicated database/project for the initial migration chain. Existing local records require a separate data migration. Do not run `goose down` or `reset` on Supabase: the baseline's Down operation drops `public` with CASCADE.

## 2. Create and configure Heroku

1. Create a **Cedar-generation Common Runtime** app, select its region, and set its stack to **container**. This is the Docker/Basic deployment path; the manifest does not provision Heroku Postgres or any add-ons.
2. Select one **Basic** web dyno. The application runs its scheduled jobs inside the API process, so use an always-on dyno.
3. Set Config Vars from [`.env.heroku.example`](../.env.heroku.example). Leave `PORT` to Heroku. For values with spaces, paste the complete value in the Dashboard; the example file is a reference, not a shell script.
4. Generate separate random values for `JWT_SECRET` and `OTP_PEPPER`, for example by running `openssl rand -hex 32` twice.
5. Put the session-pooler URL in `DATABASE_URL`. Start with the small connection pool from the example. Keep database credentials exclusively on the API host.
6. If using a restricted runtime role, set `DATABASE_MIGRATION_URL` to a DDL-capable connection. Otherwise leave it unset and release migrations use `DATABASE_URL`.
7. Set `CORS_ALLOWED_ORIGINS` to the exact initial Vercel origin, such as `https://trendmerch.vercel.app`, then update it if a custom domain is added. Separate multiple origins with commas. No trailing paths or `/`.

`scripts/migrate.sh` accepts only forward migration execution and supplies its URL to Goose through environment variables rather than command-line arguments. The schema-version table defaults to `public.goose_db_version`. If a database already uses a different Goose version table, identify and configure that table before release rather than creating a second migration history.

Source: [Heroku Docker manifest and release configuration](https://devcenter.heroku.com/articles/build-docker-images-heroku-yml).

### Email, images and courier configuration

Production startup requires SMTP even if the initial storefront has no products. With Resend SMTP, use `smtp.resend.com`, port `587`, username `resend`, the provider API key as `SMTP_PASSWORD`, `SMTP_TLS_MODE=starttls`, and a sender at your verified domain. Set `SMS_OTP_ENABLED=false`; a production phone-OTP sender is not implemented. Source: [Resend SMTP setup](https://resend.com/docs/send-with-smtp).

R2 is optional for initial startup. Product uploads need the existing `R2_*` settings. Configure bucket CORS for the exact frontend origin, allow `PUT` and the `Content-Type` header, and configure a public media base URL. The browser uploads directly to R2. Heroku disks are not used for persistent media.

Keep `PATHAO_ENABLED=false` until the production courier credentials, webhook secret and token-encryption key have been configured. Sentry is optional.

## 3. Connect API deployment

In Heroku **Deploy**, connect GitHub and select the existing API repository. Authorize access to that repository if needed. Configure automatic deployments from `main` with **Wait for CI to pass before deploy**. The API's `Go-test / build` job must succeed before the automatic deployment runs.

For the first deploy, after configuration is complete, use **Deploy Branch**. Read the build and release logs. The release must report all migrations applied before the web dyno boots. Verify the actual API URL shown by Heroku, including any generated suffix in its hostname:

```bash
curl --fail --silent --show-error https://ACTUAL_API_HOST/health
```

Expected: HTTP 200 and JSON `status` equal to `up`. A failed database ping returns HTTP 503. Confirm `/v1/products` also returns successfully.

Do not also configure a second GitHub Actions or VPS deployment for the same branch. The old SSH deployment job has been removed from this repository. Review/remove obsolete VPS credentials from repository settings when retiring the previous deployment.

## 4. Create the first administrator

Do not run the development seeder in production. It is now explicitly blocked there.

The image includes `/app/bootstrap-admin`. It creates one active administrator and grants permissions through the existing staff repository. It refuses to overwrite, reactivate or promote an existing account. Password input is read from stdin, with no fixed production password or password command-line flag.

After installing/signing in to the Heroku CLI, run this from a local Bash terminal. Replace the app, name and email:

```bash
read -r -s -p 'New administrator password: ' trendmerch_admin_password
printf '\n'
printf '%s\n' "$trendmerch_admin_password" | heroku run --no-tty --exit-code \
  --app YOUR_HEROKU_APP \
  '/app/bootstrap-admin -name "Store Owner" -email owner@example.com'
unset trendmerch_admin_password
```

Use an 8–72 byte password; a longer random password within that range is preferred. The password is not stored as a Heroku config var. Run the bootstrap once, then create other staff through the authenticated admin panel. One-off dynos can incur usage charges.

## 5. Configure and deploy Vercel

Follow the web repository's [Vercel setup guide](https://github.com/Proshant45/trendmerch-web/blob/main/docs/deployment.md) after these changes are pushed. For a local checkout, open `trendmerch-web/docs/deployment.md`.

The required settings are:

```dotenv
NEXT_PUBLIC_API_BASE_URL=https://ACTUAL_API_HOST
API_BASE_URL=https://ACTUAL_API_HOST
NEXT_PUBLIC_SITE_URL=https://YOUR_PROJECT.vercel.app
```

The frontend adds `/v1` automatically. Its server-side code prefers `API_BASE_URL`; browser code uses `NEXT_PUBLIC_API_BASE_URL`. Public values are baked into the build. Changing them requires a redeployment.

## 6. Verify and operate

- Log in at `/admin/login` with the bootstrapped account and confirm the dashboard loads.
- Check product upload/display after R2 is configured; verify email registration and reset after SMTP is configured.
- With test products, verify stock, checkout, tracking and document downloads, then confirm a scheduled drop transition runs.
- Confirm the API reconnects after a dyno restart and that database contents survive.
- Configure independent backups and prove restoration before retaining important customer/order data. Supabase Free lacks automatic backups and can pause inactive projects. Source: [Supabase backup guidance](https://supabase.com/docs/guides/platform/backups).
- Treat preview deployments separately: use a staging API/database when testing mutations. A frontend preview aimed at production can still modify production data through server actions.
- A Heroku code rollback does not undo schema migrations. Use backward-compatible migrations and forward corrections; do not roll the baseline down.

## Local verification without cloud credentials

```bash
go test ./...
go build ./...
docker build -t trendmerch-api:deployment .
```

Use an isolated PostgreSQL database to exercise the actual release script:

```bash
GOOSE_MIGRATION_DIR="$PWD/db/migrations" ./scripts/migrate.sh
```

This requires `DATABASE_URL` and the pinned Goose version on PATH. The script does not load `.env`; provide the migration environment explicitly. Local smoke tests validate the application and migration path, while an actual Supabase connection, TLS, provider grants and Heroku release still require cloud acceptance.
