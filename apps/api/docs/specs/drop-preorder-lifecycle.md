# Drop and preorder lifecycle

## Catalog and selling mode

- Products and Product Variants remain reusable catalog identities; Drop work does not create a separate kind of product.
- A Product has one customer-facing Selling Mode at a time: ready stock, preorder through one live Drop, or unavailable.
- A Product may participate in multiple Drops over time, but its Drop Sales Windows cannot overlap.
- Draft and scheduled membership does not hide a ready-stock offer. Drop Activation switches every selected Product to preorder; Drop closing makes it unavailable.
- Returning a Product to ready stock is an explicit, inventory-verified admin operation allowed after Drop Finalization. Closing, production completion, and surplus receipt never republish it automatically.
- Scheduled or live Drop membership blocks catalog changes that would invalidate a selected Product or Variant.

## Drop preparation and commercial terms

- Admins create a draft Drop, then select reusable catalog Products and explicit active Variants. “Select all variants” is a convenience, not implicit eligibility.
- A Product created inside Drop preparation is still a normal reusable catalog Product.
- Each Drop Product has a Production Minimum aggregated across its selected Variants.
- Each Drop Variant has a final preorder price and Required Advance. Draft values may use Drop/catalog defaults; scheduling snapshots the resolved values.
- The Drop determines one Payment Plan: full prepaid, advance then pre-delivery payment, or advance then COD. Customers choose only a permitted Payment Method.
- Required Advance is summed from the snapshotted per-Variant amount times quantity. Under full prepaid, the entire Order total is required. Delivery is paid with the remaining balance unless full prepaid.
- Promotions apply only when explicitly scoped to preorders and, optionally, the Drop or Product. A discount does not reduce Required Advance unless its terms say so.

## Readiness, scheduling, and activation

- Drafts may be incomplete. Scheduling or “Open now” requires Drop Readiness:
  - valid start and close times;
  - estimated delivery window;
  - complete Payment Plan and Required Advance terms;
  - at least one Drop Product and selected Drop Variant per Product;
  - storefront-ready selected Products and Variants;
  - valid resolved prices and advances;
  - Production Minimums; and
  - no overlapping Drop window for any selected Product.
- Scheduling materializes the Drop Terms. Scheduled edits are deliberate, audited, and must rerun readiness and overlap validation.
- Activation commercially locks assortment, selected Variants, prices, payment terms, and start time.
- Close-time or delivery-promise changes after activation require dedicated audited commands and Customer Notices.
- `scheduled → live` occurs automatically at `starts_at`; `live → closed` occurs automatically at `closes_at`.
- “Closing soon” is a derived display label, not a persisted status.
- Closed Drops never reopen. More demand requires a new Drop. A live Drop may be extended only before closing through the audited promise-change command.

## Preorder checkout and confirmation

- Preorder checkout accepts one live Drop, selected Drop Variant identifiers, quantities, and an idempotency key.
- The server derives Product, Variant, preorder eligibility, price, Required Advance, and Payment Plan; clients cannot declare an arbitrary Product to be a preorder.
- One Preorder contains items from exactly one Drop and no ready-stock items. A mixed customer cart creates separate Orders with separate terms and delivery promises.
- Checkout creates an Order in `pending_confirmation` with an independent Payment projection such as `unpaid` or `pending_verification`.
- Pending Preorders are visible but do not count toward Production Minimums or production quantities.
- Verification of the required payment, or an explicit audited admin exception, confirms the Preorder and makes its eligible lines count toward production.
- A payment attempt submitted before closing remains eligible for verification during reconciliation. Finalization waits for every timely attempt to resolve.
- A rejected timely attempt may receive the Drop's advertised Payment Correction Window, defaulting to 24 hours. A replacement must link to the original Preorder and cannot change demand.

## Cancellation and financial consequences

- Customers may cancel while the Drop is live. A payment awaiting verification creates a cancellation request to avoid a verification race.
- After closing, only an admin may approve an exception, and only before production starts.
- Draft or scheduled Drops may be cancelled with a reason. Cancelling a live or unfinalized closed Drop stops sales, cancels affected lines, and creates Refund Obligations.
- Cancelling in `production_pending` requires elevated permission. Normal whole-Drop cancellation is prohibited after any Production Batch starts.
- Cancellation and refund settlement are separate. A Refund Obligation remains due until an actual refund is recorded and verified.
- Partial preorder cancellation preserves unaffected lines and the original delivery charge. Full cancellation before shipment removes the delivery charge.
- Original commercial snapshots and reasons are never erased.

## Closing, reconciliation, and finalization

- Closing stops new demand and begins reconciliation; it does not start production.
- Admins resolve timely payment attempts, correction windows, confirmation exceptions, and per-Product Production Minimums.
- Below-minimum production requires an explicit authorized approval. Otherwise affected preorder lines are cancelled independently, with Order totals and Refund Obligations recalculated.
- Drop Finalization is explicit, idempotent, and audited. It expires remaining unpaid demand and creates an immutable Production Plan containing:
  - financially eligible quantity by Drop Variant;
  - preorder-line allocations;
  - Production Minimum decisions; and
  - the source commercial snapshots.
- Vendor exports and Production Batches derive from the Production Plan, not live mutable Order queries.
- An audited Production Plan revision is allowed only in `production_pending` before any batch begins. Execution-time changes use batch adjustments or replacement batches.

## Production

- One Drop may create multiple Vendor-oriented Production Batches containing locked Variant quantities.
- `production_pending` means finalized with no batch started. `in_production` means at least one batch has started and committed work remains.
- A failed batch records reason and affected quantities; the Drop remains unresolved until replacement production, approved substitution, or cancellation resolves every unit.
- Accepted units allocate directly to confirmed preorder lines in confirmation-time order and never become Available Stock first.
- Accepted surplus enters On-hand Stock only through an explicit inventory receipt and does not change Selling Mode.
- A production shortage identifies affected lines by confirmation-time priority. Admin overrides require audit.
- Substitution requires recorded customer approval. The customer may accept it and any price adjustment, wait for replacement, or cancel. No response by the deadline results in cancellation and its financial consequence.
- `production_complete` means all committed production across all batches is complete and every shortage is resolved; it does not mean Orders are delivered.

## Order fulfillment

- Preorder commercial/production progression is derived as:

  `pending_confirmation → confirmed → production_pending → in_production → ready_to_ship`

- An Order with several Products becomes ready to ship only when every remaining line has accepted units allocated. Initial preorder fulfillment does not support split shipment.
- The Delivery record is created at `ready_to_ship`; existing dispatch, delivery, return, completion, and payment settlement lifecycles then apply.
- Drop production state never substitutes for Order, Delivery, or Payment state.

## Drop lifecycle

```text
draft → scheduled → live → closed → production_pending → in_production → production_complete → archived
```

- A readiness-gated `draft → live` supports “Open now.”
- Early closing is an audited command.
- `cancelled` is terminal and available only before production begins, with tighter authorization after finalization.
- `closing_soon` and `fulfilled` are not Drop statuses.
- Production states summarize Production Plan and Production Batch facts rather than accepting arbitrary status edits.
- Archive is allowed only after production completion. It removes the Drop from discovery and active queues while retaining a read-only public page and all commercial, production, Order, and audit history.

## Permissions, audit, notifications, and reporting

- Separate permissions protect routine Drop editing, activation/cancellation, finalization, production management, below-minimum approval, promise changes, and ready-stock restoration. Payment and refund permissions remain separate.
- Sensitive commands record actor, time, reason, before/after state, and idempotency key.
- Transactional outbox events drive retryable Customer Notices. Notification failure never rolls back the business transition.
- Required notices cover payment verification/rejection, confirmation, closing, correction deadline, material promise change, cancellation and Refund Obligation, substitution, production delay, and ready-to-ship.
- Operational views and exports distinguish submitted demand, confirmed demand, finalized production quantities, batch progress, allocation, shortages/surplus, cancellations, and unsettled refunds.
