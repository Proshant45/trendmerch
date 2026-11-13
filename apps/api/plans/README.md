# Open Improvement Backlog

Reconciled against backend commit `27c3b95` on 2026-07-18.

The previous production-readiness series, plans 001–009, was completed and removed at the maintainer's request. This directory now tracks only work that has not been selected for implementation.

## Deferred findings

| Finding | Priority | Status | Notes |
|---|---|---|---|
| Enforce strict production API environment validation | P1 | DEFERRED | Fail startup when production-critical secrets or integration settings are unsafe or incomplete. |
| Add guided recovery for structurally stale ready-stock carts | P1 | DEFERRED | Give customers an actionable recovery path when catalog or variant structure changes invalidate saved cart lines. |
| Add a deployed staging smoke test | P1 | DEFERRED | Exercise production-style configuration, API startup, database migrations, and a critical commerce path in staging. |
| Separate production bootstrap/reference data from development seed data | P2 | DEFERRED | Keep required reference rows independent from local demo users and development-only fixtures. |
| Reconcile transactional-outbox consumers and retention | P1 | DEFERRED | Define which event types are consumed, retained, archived, or intentionally ignored; the notice worker currently handles only a fixed subset. |
| Replace console notification adapters with production delivery providers | P1 | DEFERRED | Durable customer notices exist, but API startup currently wires console adapters for both SMS and email. |
| Refresh stale ADR, research, and business-rule status statements | P2 | DEFERRED | Documentation still describes the outbox worker, production batches, and courier integration as wholly absent or deferred even though implementations now exist. |
| Decide the next scope for custom and bulk request fulfillment | P2 | DEFERRED | Product rules retain these workflows as post-ready-stock backlog items. |

## Status contract

`DEFERRED` means the finding is acknowledged but has no approved implementation plan. When work is selected, create a new numbered, self-contained plan and change its row to `TODO` with a link to that plan.

## Rejected findings retained for context

- Do not delete historical order size/color/type snapshots; invoices and order history must preserve the purchased presentation after catalog options change.
- Do not remove `inventory_balances.reserved_quantity`; it is part of the authoritative ledger-backed availability projection.
