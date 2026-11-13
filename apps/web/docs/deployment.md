# Vercel deployment

The frontend lives in `apps/web` in the TrendMerch monorepo. See [the cutover guide](../../../docs/monorepo.md) when reconnecting an existing Vercel project. The Go API runs on Heroku and connects to Supabase PostgreSQL. This repository's GitHub workflow runs lint, tests, build and SEO checks; it no longer deploys to the VPS.

## First project import

1. In Vercel, add a new project and import the shared TrendMerch repository. If it is absent, authorize the Vercel GitHub integration for this private repository.
2. Select **Next.js**, root directory `apps/web`, and **Node.js 22.x**. `package.json` and `.nvmrc` specify Node 22.
3. Before deploying, add the values from [`.env.vercel.example`](../.env.vercel.example) under Project Settings → Environment Variables:

   | Name | Value |
   | --- | --- |
   | `NEXT_PUBLIC_API_BASE_URL` | Actual Heroku API HTTPS origin |
   | `API_BASE_URL` | Same API origin, or a deliberate server-side alternative |
   | `NEXT_PUBLIC_SITE_URL` | Exact initial storefront HTTPS origin, such as `https://trendmerch.vercel.app` |

4. Use the real hostname supplied by Heroku, including its generated suffix. The frontend adds `/v1`; a URL already ending in `/v1` is also supported.
5. `vercel.json` installs with `npm ci` and runs `npm run build:vercel`. That command checks the deployment URLs before building and reports missing/invalid settings without printing credentials. Do not set a static-export output directory; this app requires server rendering, cookies and route handlers.
6. Set the production Git branch to `main`, deploy, and verify the assigned domain matches `NEXT_PUBLIC_SITE_URL`. If it differs, update the variable and redeploy.

The API must be deployed first. An unreachable API may leave a production homepage empty because some discovery requests intentionally fall back; a successful frontend build alone does not establish API connectivity.

Sources: [Vercel project configuration](https://vercel.com/docs/project-configuration), [build settings](https://vercel.com/docs/builds/configure-a-build).

## Environment behavior

- Browser requests use `NEXT_PUBLIC_API_BASE_URL`; server components/actions/route handlers prefer `API_BASE_URL` and fall back to the public URL.
- `NEXT_PUBLIC_*` values are baked into client bundles. Redeploy after changing them.
- `NEXT_PUBLIC_SITE_URL` is an HTTPS origin without a path, query, credentials or fragment. It controls canonical and social URLs.
- Keep Supabase database credentials, JWT secrets, SMTP credentials and R2 signing keys on Heroku. They are not frontend variables.
- The Docker-specific `http://app:8080` URL in `.env.production.example` applies only to the Compose network. It is not a Vercel endpoint.

Configure Preview variables separately. Prefer a staging API/database for previews that may create or edit data. Do not broadly allow every `*.vercel.app` origin in the API's CORS settings.

## API and image configuration

Set Heroku's `CORS_ALLOWED_ORIGINS` to the exact storefront origin, plus any deliberate additional origins. For a new custom domain, update this setting and the frontend site URL, and redeploy the frontend.

R2 uses bucket `trendmerch` and public media origin `https://media.trendmerchbd.com`. Bucket CORS must allow both `https://www.trendmerchbd.com` and `https://trendmerch-web.vercel.app` to upload with `PUT` and `Content-Type`. Add the same storefront origins to API CORS. Product uploads use the existing direct-to-R2 flow. `next.config.ts` permits remote image optimization only from that HTTPS media hostname, without custom ports or query strings. Update the API public base URL and frontend allowlist together if the media domain changes.

Admin/customer session cookies stay on the frontend origin. Server code sends JWTs to the API, so a shared cookie domain with Heroku is unnecessary.

## Deployment ownership and acceptance

Vercel's native Git integration owns deployments from `main`. GitHub Actions remains an independent check; Vercel may build concurrently with CI. Use available branch protections/review requirements before merging into `main`, or deploy manually after checks pass. No Vercel deployment token is needed by the repository workflow.

After deployment, verify the homepage, catalogue, admin login/dashboard and browser network requests. Then test R2 uploads and account email flows once their providers are configured. Check the API separately at its `/health` endpoint; a database failure returns HTTP 503.

The API repository's `docs/deployment.md` contains the Supabase setup, Heroku release migration and first-admin bootstrap instructions.

## Local checks

```bash
npm run lint
npm test
NEXT_PUBLIC_SITE_URL=https://trendmerch.example npm run build
```

To exercise the Vercel-specific URL validation, provide all public deployment settings and run `npm run build:vercel`. Standard local builds and browser tests can still target a local HTTP API.
