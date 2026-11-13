# ADR 0006: Separate Order, Delivery, and Payment Lifecycles

## Status

Accepted

## Context

Early order APIs allowed broad status mutation (`PUT /orders/:id/status`, `PUT /orders/:id/payment-status`). That pattern conflated commercial acceptance, courier progress, and money settlement into a single order row and invited contradictory states (for example, “shipped” without a delivery record, or “paid” without a payment ledger entry).

Ready-stock operations need clear commands: confirm, cancel, dispatch, deliver, record payment, record refund, request return, and inspect return. Each of those steps has different preconditions and inventory or money side effects.

## Decision

Treat Order, Delivery, and Payment as separate but coordinated lifecycles for ready-stock work.

- **Order** owns commercial state: `pending_confirmation`, `confirmed`, `completed`, `cancelled`, `returned`, `partially_returned`, and related production statuses for non-ready-stock types.
- **Delivery** owns physical fulfillment progress in a provider-neutral record: `ready`, `dispatched`, `delivered`, `returned`. Courier-specific booking states are deferred.
- **Payment** owns money facts as ledger rows on the `payments` table. Order `payment_status` and `amount_due` are cached projections recalculated from verified payments and completed refunds.

Explicit admin commands replace arbitrary status mutation for ready-stock:

| Command | Effect |
|---|---|
| Confirm | Validates payment-plan rules, reserves stock, creates delivery `ready` |
| Cancel | Allowed before dispatch; releases active reservations |
| Dispatch | Consumes all reservations and on-hand stock; delivery → `dispatched` |
| Deliver | Delivery → `delivered`; order may complete when financially settled |
| Record payment / refund | Appends ledger rows; recalculates order payment projection |
| Request / inspect return | Post-dispatch goods handling; only sellable units return to stock |

Order completion is automatic only when delivery is `delivered` and payment is settled (`paid` or `cod_received`).

Stock- and money-affecting commands require an `Idempotency-Key` and a request fingerprint so retries are safe.

## Consequences

Benefits:

- each lifecycle can evolve under its own rules without duplicating state
- inventory and money side effects attach to explicit commands
- frontend and admin UIs get clear action endpoints instead of free-form status strings

Costs:

- more endpoints and orchestration code than a single status field
- order-level `delivery_status` and `payment_status` remain denormalized projections and must stay consistent with `deliveries` and `payments`
- preorder/custom/bulk production paths still share order statuses and must not be forced through the ready-stock-only delivery table until those flows adopt the same model

## Alternatives Considered

### Single order status machine

Simpler for CRUD UIs, but encodes payment and courier facts into order status and forces every integration to update one overloaded field.

### Mirror delivery events into order status only

Would keep admin filters simple, but recreates the contradictory dual-state problem this ADR rejects.

## Related

- Spec: [ready-stock-lifecycle.md](../specs/ready-stock-lifecycle.md)
- Glossary: [CONTEXT.md](../../CONTEXT.md)
