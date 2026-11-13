# TrendMerch

Canonical repository: [Proshant45/trendmerch](https://github.com/Proshant45/trendmerch).

Bangladesh-focused merchandise commerce: a Go modular monolith and a Next.js admin panel/storefront in one repository.

| Directory | Owns |
| --- | --- |
| `apps/api` | Go API, domain modules, PostgreSQL migrations, API Docker image |
| `apps/web` | Next.js admin, storefront, typed HTTP clients, web Docker image |
| `.github/workflows` | API, web, cross-application commerce checks, API releases |
| `docs` | Repository architecture and deployment transition |

## Development

Install Go matching `apps/api/go.mod`, Node 22, npm, and Make. Docker is required for integration tests.

```sh
make install
cp apps/api/.env.example apps/api/.env
cp apps/web/.env.example apps/web/.env.local
```

Configure a development PostgreSQL database and apply all migrations as described in
[the API README](apps/api/README.md). Run `make dev-api` and `make dev-web` in separate
terminals. The defaults are API port 8080 and web port 3000. App-local `.env` files are
private; commands run from the appropriate app directory.

```sh
make check          # Go vet/tests/build and web lint/tests/build
make itest          # disposable PostgreSQL tests
cd apps/web && npx playwright install chromium && cd ../..
make commerce-e2e   # disposable PostgreSQL + real API + browser checkout
```

The web build fetches Google Fonts and needs network access. Dependencies and lockfiles
remain app-local; run an individual app's commands from its directory.

## Deployment

Heroku reads root `heroku.yml` and builds `apps/api/Dockerfile`. Vercel uses
`apps/web` as its project Root Directory. Both apps retain independent deployment
configuration. See [the monorepo decision and cutover steps](docs/monorepo.md) before
switching hosting integrations, and [the architecture review](docs/architecture-review.md)
for the changes and remaining design tradeoffs.
