# Plan 008: Prevent pending-order edits from overwriting confirmation

> **Executor instructions**: Preserve the accepted separation of order, delivery, and payment lifecycles in ADR 0006. Do not replace explicit commands with free-form status updates.
>
> **Drift check**: `git -C /home/prosh/projects/trendmerch-api diff --stat 866af59..HEAD -- internal/orders`

## Status

**Execution: DONE (2026-07-16)**

- **Priority**: P1
- **Effort**: M
- **Risk**: MED
- **Depends on**: `plans/001-checkout-lifecycle-test-baseline.md`
- **Category**: bug
- **Planned at**: frontend `7b6f097`, backend `866af59`, 2026-07-16

## Why this matters

`UpdateOrder` reads a pending order, mutates it in memory, and performs a full-row `Save`. If confirmation commits between the read and save, the stale edit can restore `pending_confirmation` while inventory reservations, delivery, invoice, and events remain confirmed. Edits must atomically require the pending state and update only allowed columns.

## Current state

- `internal/orders/service.go:478-486` reads and checks status outside a locking transaction.
- `internal/orders/service.go:614` persists after potentially lengthy recalculation and drop reads.
- `internal/orders/repository.go:308-310` uses GORM `Save`, updating every field.
- `internal/orders/lifecycle.go:465-470` confirmation locks the row and performs coordinated side effects.

## Commands

`go test ./internal/orders` and `make itest` must pass.

## Scope

**In scope**: pending-order update transaction/repository method, explicit editable-field update set, conflict error mapping, tests.

**Out of scope**: allowing edits after confirmation, preorder invoice mutation, arbitrary status editing, admin UI redesign.

## Steps

### Step 1: Add edit-versus-confirm integration tests

Coordinate two sessions so both orderings are deterministic. If confirmation wins, edit must return conflict/not-modifiable and leave confirmed projections intact. If edit wins, confirmation must use the edited address/payment values and reserve once.

**Verify**: current behavior is characterized, then the target assertion fails before the fix.

### Step 2: Make editing transactional and conditional

Perform load, validation, recalculation, and update in one transaction using a row lock or `UPDATE ... WHERE order_status='pending_confirmation'`. Replace unrestricted `Save` with an explicit allowlist of mutable fields. Return a domain conflict when zero rows update.

**Verify**: query/order status, delivery, reservation, invoice, and lifecycle event assertions all remain consistent in both race orderings.

## Done criteria

- [ ] Confirmation cannot be overwritten by a stale edit.
- [ ] Only explicitly editable columns are updated.
- [ ] Preorder invoice-affecting edit restriction remains intact.
- [ ] Unit and integration tests pass.

## STOP conditions

- Existing callers rely on `UpdateOrder` mutating status/payment projections.
- A field currently editable cannot be safely recalculated inside the transaction; report the field and caller.

## Maintenance notes

Review future admin edit fields against the explicit update allowlist; never return to full-model `Save` on lifecycle aggregates.
