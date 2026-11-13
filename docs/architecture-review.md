# Architecture review — 2026-11-13

## Scope and conclusions

Reviewed repository boundaries, local commands, CI, release/deployment configuration,
server/module wiring, inventory reads/writes, staff permission checks, and the real
checkout/customer-profile integration. Existing module tests and PostgreSQL HTTP tests
were retained. This is a focused review of those paths, not a claim of exhaustive
security or business-rule verification across every commerce workflow.

The Go modular monolith remains appropriate. Moving code into one repository does not
require merging the two runtimes, changing the database, or extracting microservices.
Keep independent deployment and native manifests, with root orchestration and shared CI.

## Fixed findings

| Finding | Consequence | Change |
| --- | --- | --- |
| Separate repositories and independent checks | Changes could pass against mocks while disagreeing with the real API | Both applications and histories share one repository; CI runs real commerce at the same commit |
| Inventory HTTP handlers and SQL lived in server wiring | Routing owned read-model joins, domain validation, and construction of write services per request | Inventory owns its handlers, read service, query interface, and SQL implementation; server wires it once |
| Movement-reason validation duplicated in server and inventory | Read/write validation could diverge | Both use inventory's existing reason rules |
| Permission middleware queried staff tables directly | Server routing bypassed the admin module's active-user/permission model | Middleware lives in admin and uses its existing `Me` service; regressions cover revocation and inactive staff |
| Inventory adjustment errors returned arbitrary database messages as HTTP 400 | Infrastructure failures looked like input mistakes and leaked internal details | Known domain errors retain 400; unexpected errors return a generic 500 |
| E2E runner applied only the baseline migration | Real checkout tests were not exercising the current schema | Runner applies every migration's Up section in order to its disposable database |
| Commerce fixtures used an obsolete customer token and invalid remote image host | Test startup/authentication failed against current app configuration | Fixtures use the current auth version and an existing local image |
| Profile update type allowed email; checkout and account always sent it | API rejects email changes, so name/address saves failed | Email removed from writable profile DTO and request state; account email is read-only; browser tests verify persisted profile edits |
| Real and mock browser suites shared build output / default discovery | Running the default suite could collect tests needing a real API, and concurrent builds could collide | Real suite excluded from mock discovery; separate real build directory, TS includes, Git and lint ignores |
| Migration changed app directory names | Compose could infer new project/volume identities | Existing Compose project names explicitly retained |
| Local CORS default pointed at port 5173 | Standard Next.js development on port 3000 was rejected | Config and example match port 3000 |
| Existing docs assumed separate repos and unimplemented features | Future development could follow stale paths and product restrictions | Root guide and app instructions updated; historical build brief labeled as historical |

## Deliberately retained design choices and limits

- Go owns domain rules and database writes; Next.js owns presentation and typed HTTP
  clients. There is no general shared-business-code package across languages.
- Cross-table inventory, dashboard, and SEO reads are explicit read models in the owning
  modules. They are not a reason to duplicate the database in the frontend.
- Several older modules (including courier, site operations, and dashboard) still couple
  service logic to GORM. Extract focused repository interfaces when changing those
  workflows, backed by their transaction/integration tests. This migration does not
  rewrite every persistence implementation or alter financial/courier transactions.
- The new read repository handles inventory queries; the existing transactional stock
  store continues to own reservation and ledger consistency. Existing concurrency tests
  and real last-unit races validate that behavior after rewiring.
- Full generated OpenAPI/TypeScript contracts are not implemented. The real suite covers
  checkout/profile behavior; other endpoints still rely on explicit DTOs and focused tests.
- This does not approve multi-instance background workers or distributed rate limiting.
  Production concurrency/scaling design remains a separate operational review.

## Verification

- Go unit tests, vet, and build.
- PostgreSQL integration tests for database, customer authentication, orders/concurrency,
  inventory HTTP behavior, permission revocation, and dashboard read models.
- Frontend ESLint, 62 unit tests, and production Next.js build.
- Eight SEO browser tests.
- Real commerce browser/API tests against a disposable database: checkout/profile saves,
  repeated last-unit races, cancellation/dispatch idempotency, and account profile saves.
- History ancestry, whitespace checks, deployment configuration paths, and local Compose
  configuration checks. Hosting cutover and live deployment are not performed.

See [the migration decision](monorepo.md) for the history strategy and hosting cutover.
