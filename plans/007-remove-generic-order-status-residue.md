# Plan 007: Remove generic order-status mutation residue

> **Executor instructions**: Work in isolated worktrees for `/home/prosh/projects/trendmerch-api` and `/home/prosh/projects/trendmerch-web`. Follow every step, preserve unrelated changes, and run every verification gate. Never use destructive git commands or broad formatting. The reviewer maintains `plans/README.md`.
>
> **Drift checks (run first)**:
> - Backend: `git diff --stat 7470b3f..HEAD -- internal/orders internal/server`
> - Frontend: `git diff --stat fea4946..HEAD -- lib/api/orders.ts lib/domain/orders.ts features/orders/actions/orders-actions.ts features/orders/components/order-status-managers.tsx`

## Status

- **Priority**: P1
- **Effort**: S
- **Risk**: LOW
- **Depends on**: plans 004–006 complete
- **Category**: tech-debt
- **Planned at**: backend `7470b3f`, frontend `fea4946`, 2026-07-18
- **Execution**: DONE — backend `8d386d0`, frontend `df1d639`

## Why this matters

Explicit confirm, cancel, dispatch, delivery, production, return, payment, and refund commands now own lifecycle changes. The old generic order-status implementation and route are already gone, but both repositories retain transition maps, a dead frontend API/action/component chain, and large commented-out backend tests that refer to nonexistent symbols. Removing this residue leaves one executable lifecycle model and makes searches/tests accurately describe the code.

## Current state

- `internal/server/routes.go:200-205` mounts order CRUD but no generic `/orders/:id/status` route.
- `internal/orders/types.go:134-211` retains `allowedOrderStatusTransitions`, `allowedPaymentStatusTransitions`, `CanTransitionOrder`, and `CanTransitionPayment`; repository-wide search finds no live production caller.
- `internal/orders/service_test.go` contains large block comments around legacy `UpdateOrderStatus` tests, including the block beginning near line 1152.
- `internal/orders/repository_integration_test.go` retains a commented legacy direct-status integration block beginning near line 581.
- `internal/orders/handler_test.go:165+` retains a commented handler test and local test-only route.
- Frontend `lib/api/orders.ts:121-127`, `features/orders/actions/orders-actions.ts:248+`, `features/orders/components/order-status-managers.tsx`, and `lib/domain/orders.ts:218+` retain the unmounted generic transition chain. `OrderStatusCard` has no importer.

Canonical lifecycle exemplars are `internal/orders/lifecycle.go`, `internal/orders/payments.go`, their mounted routes, and frontend `ready-stock-operations.tsx`/preorder/payment operation components. Do not change them.

## Scope

**Backend in scope**:

- `internal/orders/types.go`
- `internal/orders/service_test.go`
- `internal/orders/repository_integration_test.go`
- `internal/orders/handler_test.go`
- Narrow compile-only cleanup in another `internal/orders/*_test.go` if a deleted helper is referenced

**Frontend in scope**:

- `lib/api/orders.ts`
- `lib/domain/orders.ts`
- `features/orders/actions/orders-actions.ts`
- `features/orders/components/order-status-managers.tsx` (delete if empty after removal)

**Out of scope**:

- All mounted lifecycle and financial routes
- `internal/orders/lifecycle.go`, `payments.go`, returns, checkout, inventory reservations, and outbox behavior
- Order/payment status constants and display labels still used in read models/UI
- Review moderation `/status` routes; they are unrelated
- Database migrations or public response shapes

## Commands

| Purpose | Command | Expected result |
|---|---|---|
| Backend inventory | `rg -n "UpdateOrderStatus|UpdateOrderStatusRequest|CanTransitionOrder|CanTransitionPayment|allowedOrderStatusTransitions|allowedPaymentStatusTransitions" internal/orders` | no matches after editing |
| Frontend inventory | `rg -n "updateOrderStatus|allowedOrderTransitions|OrderStatusCard|/orders/.*/status" --glob '*.{ts,tsx}'` | no generic order mutation matches after editing |
| Backend tests | `GOCACHE=/tmp/trendmerch-go-build go test ./internal/orders ./internal/server` | exit 0 |
| Frontend tests | `npm test` | all pass |
| Frontend lint/build | `npm run lint && npm run build` | exit 0 |

## Git workflow

- Branch: `advisor/007-remove-order-status-residue`
- Commit independently in each repository with `refactor: remove generic order status residue`.
- Do not push, merge, or open a PR.

## Steps

### Step 1: Confirm every remaining occurrence is dead residue

Search backend and frontend plus route registration and component importers. Stop if any mounted route or imported UI still uses the generic mutation and requires replacement semantics.

**Verify**: findings match the Current state list and no additional production caller exists.

### Step 2: Remove backend transition residue

Delete both generic transition maps and their helper functions. Delete the complete commented-out legacy test blocks rather than leaving explanatory tombstones. Preserve active explicit lifecycle tests and status constants used by them.

**Verify**: backend inventory command returns no matches and focused tests pass.

### Step 3: Remove frontend mutation residue

Delete `updateOrderStatus`, its server action/import, `allowedOrderTransitions`, and the unmounted `OrderStatusCard`. Delete `order-status-managers.tsx` if it becomes empty. Preserve order status types, labels, badges, filters, and explicit operation components.

**Verify**: frontend inventory returns no generic order mutation matches; status labels/badges still have live consumers.

### Step 4: Run final verification

Run backend focused tests, frontend tests, lint, build, and `git diff --check` in both worktrees. Full backend tests may be run; report the known Docker-only database failure accurately.

## Done criteria

- [ ] No generic order/payment transition maps or helpers remain.
- [ ] No commented legacy direct-status test blocks remain.
- [ ] No frontend generic status API, action, map, or component remains.
- [ ] Explicit lifecycle operations and read-only status display remain unchanged.
- [ ] Focused backend tests and all frontend gates pass.
- [ ] Diffs contain only in-scope files.

## STOP conditions

- A mounted backend route or imported frontend UI still depends on the generic mutation.
- Removal requires changing explicit lifecycle semantics.
- An in-scope file drifted materially from the Current state.
- Verification fails twice after reasonable compile cleanup.

## Maintenance notes

Future lifecycle changes must extend an explicit idempotent command rather than restoring a generic status setter.
