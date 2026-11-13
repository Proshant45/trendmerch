# TrendMerch monorepo

`apps/api` owns the Go application, database migrations, and domain rules.
`apps/web` owns the Next.js admin panel and storefront; read its `AGENTS.md` before editing it.

For domain or HTTP contract changes, read `apps/api/docs/business-rules.md` and
`apps/api/docs/architecture-guidelines.md`. Update both consumers and producers in
one change. Keep SQL and business rules in the owning Go module; the server wires
handlers and middleware. Root `make check` verifies both applications. Run
`make itest` after persistence changes and `make commerce-e2e` after checkout changes.

Deployment paths and the repository migration decision are in
`docs/monorepo.md`. Historical app-local plans describe earlier product phases;
verify them against current code before treating them as pending work.
