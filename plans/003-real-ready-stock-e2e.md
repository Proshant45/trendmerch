# Plan 003: Prove ready-stock checkout against the real API and PostgreSQL

> **Executor instructions**: This is a cross-repository plan covering `/home/prosh/projects/trendmerch-api` and `/home/prosh/projects/trendmerch-web`. Preserve unrelated changes in both repositories. Run the real integration test with isolated disposable database state. Update the plan index when complete.
>
> **Drift checks (run first)**:
> - Backend: `git diff --stat f28853a..HEAD -- internal/orders internal/inventory internal/server cmd/api db/migrations Makefile scripts`
> - Frontend: `git diff --stat b86563f..HEAD -- e2e playwright.config.ts playwright.real.config.ts package.json features/auth app/checkout components/storefront scripts`

## Status

- **Priority**: P0
- **Effort**: M (one to two days)
- **Risk**: MED — test orchestration touches authentication, database lifecycle, and two processes
- **Depends on**: plans 001, 002, and 009
- **Category**: tests
- **Planned at**: frontend `b86563f`, backend `f28853a`, refreshed 2026-07-18
- **Execution**: DONE — backend `3150707`, frontend `0ae16f3`; the isolated real commerce gate, Docker-free tests, PostgreSQL integration suite, frontend unit/lint/build gates, and focused error-contract tests all pass

## Why this matters

The current Playwright lifecycle test uses `e2e/mock-api.mjs`, so it proves frontend behavior against hand-written fixtures rather than the Go API, migrations, PostgreSQL locks, and real response contracts. A production gate must prove that an active ready-stock product can be viewed, quoted, checked out, confirmed, and reserved without overselling.

## Current state

- `playwright.config.ts:16-18` keeps the fast mock suite on `e2e/mock-api.mjs`; preserve it.
- `playwright.real.config.ts:3-29` starts only Next.js and requires an externally running API through `REAL_E2E_API_BASE_URL`.
- `e2e/real-ready-stock.spec.ts:3-18` requires manually supplied customer/admin tokens, product slug, and variant ID.
- `e2e/real-ready-stock.spec.ts:20-68` proves one browser checkout and admin confirmation against a real API, but does not own database setup, fixture creation, API lifecycle, oversell, cancellation, dispatch, reconciliation, or teardown.
- `package.json:12` exposes `test:e2e:real`, but it is not yet the one-command isolated gate required below.
- `internal/orders/repository_integration_test.go:79+` verifies inventory-ledger lifecycle directly in Go.
- `internal/orders/repository_integration_test.go:590-675` proves two concurrent confirmations cannot reserve one unit twice.
- Backend integration tests use `RUN_INTEGRATION=1`; `make itest` is the existing entry point.
- Plan 009 made `make test` Docker-free and `make itest` the explicit PostgreSQL gate; CI now runs them separately.
- Canonical behavior: checkout is non-binding; admin confirmation atomically creates stock reservations; dispatch consumes them.

## Scope

**In scope**:

- A new real-integration Playwright config or project in the frontend
- New real lifecycle E2E spec and deterministic seed/setup helpers
- Minimal backend test/seed helpers or test-only endpoints only if authenticated production routes cannot establish fixtures
- Package/Makefile scripts needed for one-command execution
- CI workflow changes if CI exists and can provide PostgreSQL

**Out of scope**:

- Replacing the fast mock E2E suite
- Production-only test endpoints
- Guest checkout
- Courier integration
- Preorder lifecycle
- Changing the ready-stock business lifecycle

## Steps

### Step 1: Define an isolated real-integration harness

Add a separate Playwright configuration/project that starts PostgreSQL (or uses the integration database), applies all migrations, seeds a customer/admin, business profile, active category/product/image/variant, manual payment method, and inventory movement, then starts the Go API and Next.js frontend. Use deterministic identifiers but unique database/schema state per run. Never use a production or developer database without an explicit test database marker.

**Verify**: a harness health command proves PostgreSQL, `/health`, and the frontend are reachable before Playwright starts.

### Step 2: Test COD checkout through confirmation and reservation

Through the browser, authenticate the customer using the supported OTP test seam, open the real product, add a quantity, obtain a real quote, submit COD checkout, and assert the success/order page. Through authenticated admin API/UI operations, confirm the order. Assert through public/admin APIs that order status is confirmed and available stock decreased by reservation quantity while on-hand stock did not change.

**Verify**: the single real E2E test passes twice consecutively from clean database state.

### Step 3: Prove overselling is impossible

Seed one available unit, create two pending checkouts, and attempt confirmation concurrently through the real API with distinct idempotency keys. Assert exactly one succeeds, exactly one receives the mapped insufficient-stock conflict, one active reservation exists, reserved is 1, on-hand is 1, and available is 0.

**Verify**: repeat this test at least five times without flakes.

### Step 4: Cover cancellation release and dispatch consumption

For a confirmed order, cancel and assert reservation release restores availability without changing on-hand. In a separate case, dispatch and assert reservation consumption reduces both reserved and on-hand exactly once; replay the idempotency key and assert no second movement.

**Verify**: database reconciliation reports cached and ledger quantities equal after each case.

### Step 5: Add the release-gate command

Add a documented one-command script, preferably `npm run test:e2e:real` in the frontend or `make commerce-e2e` in the backend, that owns setup and teardown and exits nonzero on failure. Keep the mock suite as the fast UI gate.

**Verify**: run backend unit tests, `make itest`, frontend `npm test`, `npm run lint`, `npm run build`, and the new real E2E command.

## Done criteria

- [ ] Real Playwright traffic reaches the Go API, not `mock-api.mjs`.
- [ ] The test database applies all migrations from zero.
- [ ] Product → cart → quote → checkout → confirmation → reservation passes.
- [ ] Concurrent last-unit confirmation cannot oversell.
- [ ] Cancellation releases and dispatch consumes stock exactly once.
- [ ] Reconciliation is clean after tested lifecycle operations.
- [ ] A single documented command runs the production-critical gate.
- [ ] Test teardown leaves no server or database process behind.

## STOP conditions

- Stop if the harness could connect to a non-test database.
- Stop if fixture creation requires adding an unauthenticated or production-enabled test endpoint.
- Stop if plans 001 or 002 are incomplete or their client contracts are still changing.
- Stop if Docker/PostgreSQL is unavailable in the intended CI environment; report the required service capability instead of replacing PostgreSQL with mocks.

## Maintenance notes

Keep this suite narrow and production-critical. Add cases only for money, stock, authentication, and irreversible lifecycle transitions. Mock E2E remains appropriate for broad visual flows; this suite exists to catch cross-repository contract and transaction failures.
