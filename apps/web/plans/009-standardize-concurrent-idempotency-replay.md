# Plan 009: Replay concurrent idempotent commands consistently

> **Executor instructions**: Migrate incrementally behind characterization tests. Do not change operation names, fingerprints, or public response semantics without an explicit compatibility decision.
>
> **Drift check**: `git -C /home/prosh/projects/trendmerch-api diff --stat 866af59..HEAD -- internal/orders internal/drops internal/inventory db/migrations`

## Status

**Execution: DONE (2026-07-16)**

- **Priority**: P1
- **Effort**: L
- **Risk**: HIGH
- **Depends on**: `plans/001-checkout-lifecycle-test-baseline.md`, `plans/007-atomic-preorder-close-boundary.md`, `plans/008-atomic-pending-order-edits.md`
- **Category**: bug, tech-debt
- **Planned at**: frontend `7b6f097`, backend `866af59`, 2026-07-16

## Why this matters

Checkout, order lifecycle, drop lifecycle, payments, returns, and inventory each implement check-then-insert idempotency differently. Two simultaneous identical requests can both observe no record; one succeeds and the other returns a uniqueness or invalid-state error instead of replaying the committed result. Critical stock and money commands need one concurrency-safe contract.

## Current state

- `internal/orders/checkout.go:114-127` checks before inserting at `:217`.
- `internal/orders/lifecycle.go:451-466` checks before aggregate lock and later transition insert.
- `internal/drops/lifecycle.go:310-319` has the same ordering.
- `internal/orders/payments.go:315-342` uses payment rows as a separate idempotency mechanism.
- Existing unique constraints protect persistence but are not translated into replay.

## Commands

- `go test ./...`
- `make itest`
- Relevant concurrency suites with `-race` where supported and `-count=10`

## Scope

**In scope**: a transaction-aware idempotency primitive and staged migration of checkout, order/drop lifecycle, payments, returns, and inventory command families; compatibility tests; migration only if unavoidable.

**Out of scope**: changing business state machines, deleting historical idempotency/transition records, cross-service distributed idempotency.

## Steps

### Step 1: Specify and characterize the shared contract

Document: key scope, operation, aggregate/resource identity, request fingerprint, in-progress behavior, committed replay, conflicting payload response, failed transaction cleanup, and response reconstruction. Add concurrent identical and conflicting-key tests for each command family before refactoring.

**Verify**: tests deterministically reproduce current loser errors.

### Step 2: Implement atomic claim-or-replay

Prefer an atomic insert/claim with unique-conflict reload, or advisory/key-row locking scoped to the transaction. A loser must wait for or load the winner, validate operation/fingerprint/aggregate, and reconstruct the same successful response. Failed transactions must not leave a permanent in-progress claim.

**Verify**: primitive-level Postgres tests cover identical, conflicting, rollback, and retry-after-timeout cases.

### Step 3: Migrate one command family at a time

Recommended order: checkout; order lifecycle; drop lifecycle; payments/payment attempts; returns; inventory. Keep old storage records readable during migration. Run the full suite after each family and commit separately.

**Verify**: simultaneous identical calls both return success/equivalent resources; conflicting payloads return the domain idempotency conflict.

## Done criteria

- [ ] All scoped command families share documented replay semantics.
- [ ] Concurrent identical requests no longer expose database uniqueness errors.
- [ ] Conflicting payloads remain rejected.
- [ ] Full unit/integration suites pass repeatedly.
- [ ] Migration preserves existing records or includes a verified compatibility path.

## STOP conditions

- A command cannot reconstruct a prior response from its stored resource reference.
- Existing operation names/fingerprints collide across command families.
- Migration would invalidate live idempotency keys without a rollout strategy.
- Deadlocks appear under repeated concurrency tests.

## Maintenance notes

This is intentionally last because plans 007 and 008 establish lock ordering first. Review each migrated family independently; a big-bang rewrite is too risky.
