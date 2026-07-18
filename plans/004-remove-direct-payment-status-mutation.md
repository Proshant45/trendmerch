# Plan 004: Remove direct order payment-status mutation

> **Executor instructions**: Work in isolated worktrees for `/home/prosh/projects/trendmerch-api` and `/home/prosh/projects/trendmerch-web`. Follow this plan step by step, preserve every unrelated working-tree change, and never use `git reset`, `git checkout`, `git clean`, or broad formatting commands. Run every verification gate. When done, update plan 004 in `plans/README.md`.
>
> **Drift checks (run first)**:
> - Backend: `git diff --stat d816a0f..HEAD -- internal/orders/service.go internal/orders/handler.go internal/orders/types.go internal/orders/service_test.go internal/server/routes.go`
> - Frontend: `git diff --stat 42ece68..HEAD -- lib/api/orders.ts lib/domain/orders.ts features/orders/actions/orders-actions.ts features/orders/components/order-status-managers.tsx`
> Compare the live symbols named below before editing. If a payment-status route has since been mounted or an external caller is found, stop and report.

## Status

- **Execution**: DONE — backend `a9ab2dc`, frontend `8986107`
- **Priority**: P0
- **Effort**: S
- **Risk**: LOW-MED
- **Depends on**: none
- **Category**: tech-debt / correctness
- **Planned at**: backend `d816a0f`, frontend `42ece68`, 2026-07-18

## Why this matters

`UpdateOrderPaymentStatus` directly changes the order's cached payment projection and `amount_due` without creating a payment ledger row, using an idempotency key, issuing a financial document, or writing an outbox event. The current router does not expose its handler, so this is dead code that offers a second, invalid payment lifecycle to future callers. Removing it makes the ledger-backed financial commands the only way to record money.

## Current state

- `internal/orders/service.go:15-27` exposes `UpdateOrderPaymentStatus` on `Service`.
- `internal/orders/service.go:723-753` validates a projection transition, mutates `PaymentStatus` and `AmountDue`, then calls `UpdateOrder` directly.
- `internal/orders/handler.go:682-702` contains an unmounted HTTP handler for it.
- `internal/orders/types.go` defines `UpdatePaymentStatusRequest`; search for all uses before removal.
- `internal/orders/service_test.go:1331+` tests direct `advance_paid` and `paid` projection mutation.
- `internal/server/routes.go` mounts explicit ledger/lifecycle operations and does not mount `UpdateOrderPaymentStatus`.
- The ledger-backed exemplar is `internal/orders/payments.go`: financial mutations run transactionally, use idempotency keys, insert payment facts, recalculate projections, and emit related records.

The documented invariant is that payment state is separate from order state and payment facts drive the cached projection. Do not replace this method with another projection mutator.

## Commands

| Purpose | Command | Expected result |
|---|---|---|
| Find callers | `rg -n "UpdateOrderPaymentStatus|UpdatePaymentStatusRequest" --glob '*.go'` | only the known service, handler, DTO, and tests before editing |
| Focused tests | `GOCACHE=/tmp/trendmerch-go-build go test ./internal/orders ./internal/server` | exit 0 |
| Full unit suite | `GOCACHE=/tmp/trendmerch-go-build go test ./...` | all packages pass when Docker is available; otherwise only the known Docker-provider failure in `internal/database` is acceptable and must be reported |
| Integration | `GOCACHE=/tmp/trendmerch-go-build make itest` | exit 0 with PostgreSQL/Docker available |

## Scope

**In scope**:

- `internal/orders/service.go`
- `internal/orders/handler.go`
- `internal/orders/types.go`
- `internal/orders/service_test.go`
- Narrowly related compile fixes in order test fakes only if the removed interface method requires them
- `plans/README.md`

**Out of scope**:

- `internal/orders/payments.go` behavior
- Payment, refund, payment-attempt, COD collection, and courier-payout routes
- Removing payment status constants or transition helpers still used by ledger-backed code
- Changing public response fields
- Any database migration

Frontend files in scope:

- `/home/prosh/projects/trendmerch-web/lib/api/orders.ts`
- `/home/prosh/projects/trendmerch-web/lib/domain/orders.ts`, limited to `allowedPaymentTransitions`
- `/home/prosh/projects/trendmerch-web/features/orders/actions/orders-actions.ts`
- `/home/prosh/projects/trendmerch-web/features/orders/components/order-status-managers.tsx`

Frontend display-only `PaymentStatus`, `paymentStatusLabels`, and `PaymentStatusBadge` are out of scope and must remain.

## Git workflow

- Suggested branch: `advisor/004-remove-direct-payment-status`
- Use the repository's conventional commit style, e.g. `refactor: remove direct payment status mutation`.
- Do not commit, push, or open a PR unless instructed by the operator.

## Steps

### Step 1: Prove the path is unmounted and unused

Search all Go code for the method, handler, and request DTO. Confirm no route registration references the handler and no non-test service caller invokes the method. Confirm the known frontend dependency is limited to the API helper, server action, transition component, and transition map listed above.

**Verify**: `rg -n "UpdateOrderPaymentStatus|UpdatePaymentStatusRequest|payment-status" internal cmd` shows no mounted route and only the known dead path. A frontend repository-wide search finds no additional consumer requiring replacement behavior.

### Step 2: Remove the dead API surface

Remove `UpdateOrderPaymentStatus` from `Service`, delete its implementation, delete `Handler.UpdateOrderPaymentStatus`, and remove `UpdatePaymentStatusRequest` if it has no remaining callers. Remove tests whose only purpose is validating the forbidden direct mutation. Do not remove shared payment constants or `CanTransitionPayment` unless a fresh search proves they are unused everywhere.

**Verify**: `rg -n "UpdateOrderPaymentStatus|UpdatePaymentStatusRequest" --glob '*.go'` returns no matches.

### Step 2b: Remove the stale frontend transition chain

Remove `updateOrderPaymentStatus` from `lib/api/orders.ts`, its import and `updateOrderPaymentStatusAction` from `features/orders/actions/orders-actions.ts`, and `OrderPaymentStatusCard` plus payment-transition-only imports from `features/orders/components/order-status-managers.tsx`. Remove `allowedPaymentTransitions` from `lib/domain/orders.ts` after confirming it has no remaining use. Preserve payment status types, labels, badges, filters, read-only displays, ledger-backed payment forms, and explicit payment/refund/COD commands.

**Verify**: `rg -n "updateOrderPaymentStatus|allowedPaymentTransitions|/payment-status" --glob '*.{ts,tsx}'` returns no matches. `paymentStatusLabels` and `PaymentStatusBadge` still have read-only consumers.

### Step 3: Verify ledger-backed financial behavior remains intact

Run the order and server suites. Confirm payment, refund, payment-attempt, COD collection, courier payout, idempotency, and document tests still compile and pass. Do not weaken those tests to make this deletion compile.

**Verify**: `GOCACHE=/tmp/trendmerch-go-build go test ./internal/orders ./internal/server` exits 0.

### Step 4: Verify the frontend

Run `npm test`, `npm run lint`, and `npm run build` in the frontend worktree. No replacement UI test is required for deleting an unimported component, but the TypeScript build must prove the import graph is clean.

**Verify**: all three commands exit 0.

## Test plan

No replacement test is required for unreachable deleted behavior. Existing tests for `internal/orders/payments.go` and mounted server routes are the characterization coverage. Add a small route-absence assertion only if an existing route-registration test already provides a clean pattern; do not build new routing infrastructure solely for this deletion.

## Done criteria

- [ ] The service interface has no direct payment projection mutator.
- [ ] The dead handler and request DTO are gone.
- [ ] `rg -n "UpdateOrderPaymentStatus|UpdatePaymentStatusRequest" --glob '*.go'` returns no matches.
- [ ] Ledger-backed payment and refund commands are unchanged.
- [ ] The frontend has no API helper, action, transition control, or transition map for direct payment-status mutation.
- [ ] Read-only payment status display and ledger-backed operation UIs remain.
- [ ] Focused tests pass.
- [ ] Frontend tests, lint, and build pass.
- [ ] Integration tests pass, or Docker unavailability is reported without claiming success.
- [ ] Unrelated working-tree changes remain intact.

## STOP conditions

- A route or production caller now uses the method.
- Additional frontend consumers require replacement behavior rather than deletion.
- Removal requires changing ledger-backed financial semantics.
- An in-scope file has conflicting user changes that cannot be preserved cleanly.
- A verification command fails twice after reasonable compile fixes.

## Maintenance notes

Future payment operations must record immutable financial facts through the ledger-backed service; reviewers should reject any new method that writes `orders.payment_status` as the primary operation.

## Execution finding — 2026-07-18

Execution stopped during dependency discovery before any source edit. The backend path is unmounted as expected, but the separate frontend repository still actively imports and calls it:

- `/home/prosh/projects/trendmerch-web/lib/api/orders.ts:129-135` defines `updateOrderPaymentStatus` against `/admin/orders/:id/payment-status`.
- `/home/prosh/projects/trendmerch-web/features/orders/actions/orders-actions.ts:266-274` exposes the corresponding server action.
- `/home/prosh/projects/trendmerch-web/features/orders/components/order-status-managers.tsx:109-183` renders the legacy payment transition control.

No application files were changed during the first attempt. The operator subsequently authorized changes in both repositories, and this plan was revised into the cross-repository deletion above.
