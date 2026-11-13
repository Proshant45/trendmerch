# ADR 0007: Inventory Ledgers With Cached Variant Totals

## Status

Accepted

## Context

The first catalog MVP stored `stock_quantity` and `reserved_quantity` directly on `product_variants`. That made availability cheap to read but made it hard to audit adjustments, support multi-location stock later, or reconcile counters after bugs or partial failures.

Ready-stock confirmation must reserve stock atomically, dispatch must consume reserved units, and returns must restore only sellable units. Operators also need discretionary restock and correction movements with notes.

## Decision

Model ready-stock inventory as location-aware ledgers plus cached balances.

- **`inventory_locations`** — physical or logical places. One default location (`main`) is seeded; all records remain location-aware for future multi-location use.
- **`inventory_movements`** — immutable on-hand deltas with reason, optional note, source reference, actor, and unique idempotency key.
- **`stock_reservations`** — one active reservation per confirmed order item (`active` → `released` or `consumed`).
- **`inventory_balances`** — transactional cached projection of on-hand and reserved quantity per `(variant_id, location_id)`.

Available stock for checkout and confirmation is:

```text
available = max(0, on_hand - reserved)
```

Movement reasons for the first cut: `initial_stock`, `restock`, `correction_increase`, `correction_decrease`, `dispatch`, `return_to_stock`, `damage`, `loss`.

Rules:

- discretionary corrections require an explanatory note
- automated movements (dispatch, return-to-stock) reference their source and are idempotent
- truthful on-hand may fall below reserved (shortage); shortages block new allocation and must be resolved by operators
- reconciliation reports ledger vs cache discrepancies and never silently repairs them
- the legacy `product_variants.stock_quantity` / `reserved_quantity` columns were removed after the database reset; ready-stock flows read ledger-backed balances exclusively

Catalog merchandising (price override, active flag) stays on the variant; stock identity is the variant’s SKU and inventory rows.

## Consequences

Benefits:

- full audit trail for stock changes
- safe concurrent reservation at confirmation
- clear separation between presentation variants and inventory operations
- path to multi-location inventory without redesigning order lines

Costs:

- more tables and transactional updates than counters alone
- operators must use inventory APIs instead of editing stock fields on the product form
- the compatibility cleanup is complete, leaving one live inventory representation

## Alternatives Considered

### Counters only on variants

Fast and simple, but weak auditability and no natural multi-location model.

### Full warehouse WMS from day one

Too heavy for a single-location social-commerce MVP. Location-aware ledgers keep the door open without WMS complexity.

## Related

- Spec: [ready-stock-lifecycle.md](../specs/ready-stock-lifecycle.md)
- Glossary: Available Stock, On-hand Stock, Reserved Stock, Inventory Movement in [CONTEXT.md](../../CONTEXT.md)
