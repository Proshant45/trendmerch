# Plan 007: Make preorder creation atomic with drop closure

> **Executor instructions**: This is a concurrency-sensitive backend change. Run real PostgreSQL integration tests. Do not weaken close-time validation.
>
> **Drift check**: `git -C /home/prosh/projects/trendmerch-api diff --stat 866af59..HEAD -- internal/orders internal/drops`

## Status

**Execution: DONE (2026-07-16)**

- **Priority**: P1
- **Effort**: M
- **Risk**: MED
- **Depends on**: `plans/001-checkout-lifecycle-test-baseline.md`, `plans/005-authoritative-preorder-quote.md`
- **Category**: bug
- **Planned at**: frontend `7b6f097`, backend `866af59`, 2026-07-16

## Why this matters

Preorder eligibility is currently read before order creation without synchronizing with the close command. Checkout and closure can race, allowing demand to commit after the campaign has closed. The final transactional insert must be conditional on the drop still being live and inside its window.

## Current state

- `internal/orders/service.go:351-355` reads drop/payment rule before entering the order transaction.
- `internal/orders/service.go:384-417` creates the order in a separate transaction callback.
- `internal/orders/service.go:165-178` rechecks status/time per line but does not lock the drop.
- `internal/drops/lifecycle.go:319-344` locks the drop while transitioning it closed.

## Commands

- `go test ./internal/orders ./internal/drops`
- `make itest`
- Frontend smoke gates: `npm run lint && npm run build`

## Scope

**In scope**: preorder transaction/read adapter, drop row/active-term locking or conditional invariant, integration tests.

**Out of scope**: changing close semantics, reopening drops, reserving preorder inventory, changing order pricing.

## Steps

### Step 1: Add a deterministic failing race test

Using separate PostgreSQL connections and explicit barriers, pause checkout after eligibility resolution, close the drop, then resume checkout. Assert no order/order items/invoice/idempotency record commit after close. Add the inverse ordering and assert checkout succeeds before close and closure succeeds afterward.

**Verify**: the regression test fails on current behavior for the expected reason.

### Step 2: Move authoritative drop/term validation into the order transaction

Acquire a lock compatible with the lifecycle close lock, or use an equivalent conditional SQL invariant. Validate the active term, `status=live`, and `starts_at <= now < closes_at` in the same transaction that creates the order and invoice. Ensure every item belongs to that exact active term version.

Avoid lock-order inversion: document and consistently acquire drop before order-related rows.

**Verify**: race test and existing preorder checkout/finalization tests pass repeatedly with `-count=10`.

## Done criteria

- [ ] No order can commit after closure wins the lock/race.
- [ ] An order committed before closure remains valid.
- [ ] No partial invoice/idempotency artifacts remain on rejection.
- [ ] Package and integration tests pass.

## STOP conditions

- TransactionRunner cannot expose the database/locking operation without a broad architectural rewrite.
- Lock ordering introduces a reproducible deadlock.
- Legacy and current lifecycle require incompatible invariants; report separately.

## Maintenance notes

Any future capacity limit must be checked under this same transactional boundary.
