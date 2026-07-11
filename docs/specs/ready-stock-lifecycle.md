# Ready-stock lifecycle completion

## Catalog

- Categories form an arbitrary-depth, cycle-free tree with globally unique slugs. Products have one direct category and parent browsing includes descendants. Inactive ancestors hide their branch without rewriting descendants.
- Products own ordered generic options and option values. Variants are atomically reconciled from Cartesian combinations, capped at 100. Products without options have one default variant.
- Product codes and variant SKUs are globally unique and immutable. Used variant identities cannot be structurally rewritten; removing values deactivates variants and preserves history.
- Product activation requires an effectively active category, an active variant, a primary image, and valid resolved prices. Zero stock is allowed. Archive is terminal and all catalog deletion is logical.

## Inventory

- On-hand stock is physical sellable stock; reserved stock is allocated but undispatched stock; available stock is `max(0, on_hand - reserved)`.
- Every on-hand change has an immutable, location-aware movement. Every confirmed order item has a persistent reservation. Variant counters are transactional cached projections.
- Initial reasons are initial stock, restock, correction increase/decrease, dispatch, return to stock, damage, and loss. Discretionary adjustments require notes; automated movements reference their source and are idempotent.
- Truthful on-hand may fall below reserved. Such shortages block new allocation and require explicit admin resolution. Reconciliation reports but never silently repairs discrepancies.

## Orders, delivery, and returns

- Ready-stock checkout performs a non-binding availability check. Pending orders reserve nothing and expire after a configurable 24 hours.
- Confirmation atomically validates payment rules, reserves all items, and commercially locks items, quantities, address, and pricing. COD becomes COD-pending; prepaid must already be paid.
- Order, delivery, and payment are distinct coordinated lifecycles. Explicit commands replace arbitrary status mutation.
- Whole-order dispatch consumes all reservations and on-hand stock atomically. Before dispatch cancellation releases reservations; after dispatch, goods use item-and-quantity Returns.
- Minimal provider-neutral Delivery states are ready, dispatched, delivered, and returned. Courier-specific modeling is deferred.
- Return dispositions are sellable, damaged, and rejected. Only sellable accepted units return to stock. Exchanges are a linked Return and replacement Order.
- Completion is automatic only after delivered and financially settled. Returns may be partial. Delivery charges are non-refundable after dispatch except an explained admin override.

## Payments and money

- Payments belong directly to Orders and may reference parent payments for refunds. Verified payment records are the financial source of truth; Order totals/status are cached projections.
- Money uses integer BDT poisha. Customer settlement is nearest-taka half-up with an explicit rounding adjustment. Prices are VAT-inclusive.
- Refunds cannot exceed verified receipts and require cancellation, accepted return quantities, or an explained correction.

## Operations

- Stock- and money-affecting commands require idempotency. Audit records identify customer, admin, system, or future courier actors.
- Named admin permissions protect catalog, inventory, order, and payment actions; one authorized admin is sufficient.
- Lifecycle facts are persisted to a transactional outbox. One default inventory location is seeded while all inventory records remain location-aware.
- Breaking API/schema changes and development database resets are allowed. Completion requires unit, PostgreSQL integration, and end-to-end HTTP coverage.
