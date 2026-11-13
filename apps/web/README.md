# TrendMerch Web

Next.js admin panel and storefront. Run commands here (`apps/web`), or use the root
Makefile to coordinate with the Go API.

```sh
npm ci
cp .env.example .env.local
npm run dev
```

The browser uses `NEXT_PUBLIC_API_BASE_URL`; server rendering uses `API_BASE_URL`.
The Go API owns business decisions, permissions, inventory, and order state. Frontend
HTTP clients live in `lib/api`; mock servers belong to the test suite.

Validation: `npm run lint`, `npm test`, `npm run build`. Mock browser tests use
`npm run test:e2e`; real commerce tests run through root `make commerce-e2e` so the API
and PostgreSQL fixtures are created together.

For deployment, use [the Vercel guide](docs/deployment.md) with Root Directory `apps/web`.
Repository setup and migration rationale are in [the root README](../../README.md).
