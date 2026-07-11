# ADR 0008: Use a Transactional Outbox for Lifecycle Events

## Status

Accepted

## Context

Ready-stock commands change orders, deliveries, payments, returns, and inventory in the same database. Downstream work will eventually include notifications, courier sync, reporting, and admin audit feeds. Publishing those side effects only after the HTTP handler returns risks lost work if the process crashes between commit and publish.

Introducing an external message broker now would add operational cost before those consumers exist.

## Decision

Persist important lifecycle facts to a transactional outbox in the same database transaction as the business change.

Table: `outbox_events`

| Column | Role |
|---|---|
| `event_type` | Stable event name (e.g. `OrderConfirmed`, `DeliveryDispatched`, `PaymentSettled`) |
| `aggregate_type` / `aggregate_id` | Source aggregate |
| `payload` | JSON snapshot of essential fields |
| `occurred_at` | Event time |
| `processed_at` | Null until a worker handles the event |

Writers include order lifecycle, payment/refund settlement, returns, and inventory movements.

An internal worker may process unprocessed events initially, with **no message-broker commitment**. The worker is allowed to start as a no-op or delayed feature; the schema and write path are the hard boundary.

## Consequences

Benefits:

- business commits and integration facts share one atomic boundary
- future consumers can be added without rewriting core commands
- retries and reprocessing are possible from durable rows

Costs:

- until a worker marks `processed_at`, events accumulate unread (current implementation writes events but does not yet process them)
- payload shape must stay backward-compatible or versioned as consumers appear
- outbox growth needs retention policy later

## Alternatives Considered

### Fire-and-forget side effects in the handler

Simpler, but loses events on crash and couples HTTP latency to integrations.

### External broker from day one

Useful at scale, premature for a single-process modular monolith without consumers.

## Related

- Architecture: outbox-style publishing in [architecture-guidelines.md](../architecture-guidelines.md)
- Spec: [ready-stock-lifecycle.md](../specs/ready-stock-lifecycle.md)

## Implementation note

As of the ready-stock foundation work, producers write `outbox_events` rows. A processing worker that sets `processed_at` is still incomplete and should be treated as follow-up work, not as an alternative to the outbox table.
