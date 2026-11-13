# Admin Dashboard

## Outcome

Replace the basic `/admin` overview with a permission-aware hybrid dashboard that gives live Operational Queues and business performance equal prominence. The dashboard helps a small TrendMerch team decide what to do next while preserving precise distinctions between accepted commerce, customer payment, courier settlement, refunds, and fulfilment outcomes.

The backend owns the dashboard read model through `GET /admin/dashboard`. Existing command and resource APIs remain authoritative for mutations and drill-down workflows.

## Reporting ranges

The default range is `30d`. Supported ranges are:

- `24h`: the rolling 24 hours ending at `snapshot_at`, compared with the immediately preceding 24 hours.
- `7d`: from the start of the Asia/Dhaka calendar day six days before `snapshot_at` through `snapshot_at`, compared with the equivalent elapsed portion of the preceding seven calendar days.
- `30d`: the same calendar-aligned rule across 30 days.
- `custom`: inclusive Asia/Dhaka start and end dates, capped at `snapshot_at` when the end is in the future.

Custom ranges must not exceed 366 days. Trend buckets are hourly for `24h` and daily for all longer ranges. The response includes the resolved current and comparison boundaries so clients never reconstruct time semantics.

## Canonical performance metrics

All money is integer poisha and rendered as BDT.

- **Confirmed Order Value** is the sum of accepted Order totals attributed by `confirmed_at`. Pending and cancelled Orders are excluded.
- **Net Settled Receipts** is verified non-COD customer payment plus completed courier payout, minus completed refunds, attributed by the corresponding Payment ledger event timestamp. COD customer collection before courier payout is excluded.
- **Confirmed Orders** is the number of Orders confirmed in the selected range.
- **Average Confirmed Order Value** is Confirmed Order Value divided by Confirmed Orders.
- **Completed Refunds** is completed refund value attributed by refund settlement time.
- **Outstanding Refund Obligations** is the live amount remaining on due or partially settled Refund Obligations and is not constrained by the analytics range.

Each ranged metric includes the current value, comparable previous value, and percentage change when the previous value is non-zero. Direction is semantic: increases in refunds, return rate, failure rate, or elapsed fulfilment time are not presented as success.

## Cohorts and breakdowns

- Commerce mix, top products, top variants, and customer metrics use Orders whose `confirmed_at` is inside the selected range.
- Order-type, delivery-zone, and Source Attribution breakdowns use confirmed Order count and Confirmed Order Value.
- Payment-method mix uses Net Settled Receipts inside the selected range.
- Product rankings use confirmed, non-cancelled Order Item quantity and value.
- A repeat purchasing Customer has at least one confirmed Order before the selected-range Order. Orders without a linked Customer are excluded from new-versus-repeat analysis, and the excluded count is returned.
- Confirmation-to-dispatch time is measured for deliveries dispatched inside the selected range.
- Delivery failure rate uses resolved Delivery Attempts inside the selected range.
- Return rate uses inspected, non-rejected returned item quantity against eligible dispatched item quantity. The response includes numerator and denominator counts.

The dashboard does not calculate visitor conversion, cart abandonment, product-view conversion, gross profit, margin, or net profit. Traffic events and product costs are not modeled. Source and UTM data are Order Attribution, not conversion analytics.

## Operational Queues

Operational Queues always represent live state and are never constrained by the analytics range. Each queue item includes a stable key, label, count, oldest waiting timestamp when meaningful, severity, required permission, and filtered admin destination.

### Orders and payments

- Orders in `pending_confirmation`.
- Payment Attempts in a staff-reviewable submitted state.
- Orders in `cod_payout_pending`.
- Refund Obligations in `due` or `partially_settled`.

### Fulfilment and delivery

- Orders in `ready_to_ship`, or ready Delivery records awaiting dispatch.
- Delivery booking states `failed` or `unknown`.
- Deliveries with `reconciliation_required = true`.
- Failed Delivery Attempts that have not reached a later successful outcome.
- Returns in `requested` or `received`.

### Drops and production

- Live Drops closing within 24 hours.
- Closed Drops not yet finalized, including reconciliation blockers.
- Unresolved Payment Correction Windows.
- Production Shortages in `open`.
- Production Batches in `failed`.
- Production Substitutions in `pending`.

### Inventory and catalog

- Inventory reconciliation mismatches.
- Active Ready Stock variants with zero Available Stock.
- Products that cannot activate because an active Category, active Variant, primary Product Image, or valid resolved price is missing.

### Customers and support

- Open or in-progress Support Requests with `urgent` or `high` priority.
- Support Requests whose `next_follow_up_at` has passed.
- Unassigned open or in-progress Support Requests.
- Product and Service Reviews in `pending`.
- Customer Notices in `failed` or `dead`.

Hard failures and reconciliation problems are urgent immediately. Explicitly breached deadlines are overdue. Other work is sorted by business priority and then age; age is displayed without inventing an SLA or overdue threshold. Healthy zero-count queue rows collapse in the interface.

Custom Requests and Bulk Requests are excluded until their persisted workflows and API resources exist.

## Permissions

- Any active staff user may request the dashboard.
- `dashboard.finance.view` gates all monetary metrics, monetary trend series, payment-method value, and value-based rankings. It is granted to admins by default.
- Non-monetary operational groups reuse their domain permissions.
- Unauthorized sections are omitted entirely; they are not returned as zero or unavailable.
- The dashboard is team-wide. Support may additionally return `assigned_to_me` and `unassigned` counts because Support Requests have an assignment model. Other domains must not imply ownership they do not persist.

## Response and availability

The response contains:

- `snapshot_at`, `timezone`, and resolved current/comparison range boundaries.
- `performance`, when authorized, from one consistent database snapshot.
- Five permission-aware Operational Queue groups.
- Explicit availability metadata for every included group.

Performance succeeds or fails as one block. Operational groups may fail independently and return `status: "unavailable"` with a stable non-sensitive reason code. An unavailable group is never represented by zero. Authentication, authorization, range validation, or complete performance failure returns an appropriate request-level error.

## Frontend behavior

- Preserve the current TrendMerch admin shell and design system.
- Give performance and operations balanced prominence on desktop.
- Show Operational Queues before performance on narrow screens.
- Encode the selected preset or custom dates in the URL.
- Fetch a fresh snapshot on load and range changes.
- Auto-refresh every 60 seconds only while the document is visible and online.
- Preserve the last verified snapshot during refresh, show the snapshot age, and provide manual retry.
- Every summary links to an existing filtered admin workflow; mutations remain on the destination screen.
- Charts use the existing restrained neutral palette with earned cobalt emphasis, include accessible names and text/table summaries, and do not rely on color alone.
- Empty states explain that the queue is clear or that the selected range has no activity. Unavailable states are distinct from empty states.

## Acceptance

- Financial values match the Payment ledger and never count COD customer collection as settled before courier payout.
- Current and comparison ranges follow Asia/Dhaka boundaries exactly.
- Managers do not receive or render monetary data without `dashboard.finance.view`.
- One failed Operational Queue query does not erase verified dashboard sections.
- Zero, unavailable, unauthorized, loading, stale-refresh, and populated states are visually and semantically distinct.
- The dashboard is keyboard accessible, readable at mobile widths, and respects reduced motion.
- Backend unit and integration tests cover ranges, permissions, financial formulas, queue mapping, and partial availability.
- Frontend tests cover range URLs, role/permission visibility, formatting, empty/unavailable states, and refresh pausing.
