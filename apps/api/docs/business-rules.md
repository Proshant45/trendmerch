# Business Rules

TrendMerch is a Bangladesh-focused social-commerce T-shirt platform. The system supports ready-stock products, preorder drops, custom requests, bulk/group requests, manual payments, and manual courier delivery first.

## 1. Core Model

The business is **trend/drop/preorder-first**, not inventory-first.

Main flows:

```text
Social traffic -> product/drop page -> order/preorder -> payment/advance -> production or stock dispatch -> courier delivery
```

Supported order types:

| Type | Description |
|---|---|
| `ready_stock` | Product is already available in stock. |
| `preorder` | Product belongs to a drop; production starts after preorder closes. |
| `custom` | Customer submits a custom design request; admin quotes before order creation. |
| `bulk` | Group/event/team order; admin quotes before order creation. |
| `manual` | Admin-created order from social media or offline source. |

## 2. Product Rules

- A `product` is the public sellable item.
- A `product_variant` is the purchasable combination of a product’s option values (or one default variant when the product has no options).
- A `product_design` is the design/artwork concept and can be reused across products.
- Categories form a cycle-free tree with globally unique slugs. Each product has one direct category; parent browsing includes descendants. An inactive ancestor hides the branch from public navigation.
- Products own ordered options and option values. Variants are reconciled from the Cartesian matrix (cap 100). Structural option changes that rewrite used variant identities are blocked.
- Product codes and variant SKUs are globally unique and immutable once assigned.
- Product activation requires an effectively active category, at least one active variant, a primary image, and valid resolved prices. Zero stock does not block activation. Archive is terminal; catalog deletion is logical.

Product availability:

- Ready-stock availability comes from inventory balances: `max(0, on_hand - reserved)` at the default location.
- Preorder availability comes from membership in a live drop.
- Custom and bulk products are request/quote flows, not normal checkout products.

Money:

- All money is integer BDT **poisha**. Customer settlement rounds to nearest whole taka (half-up) with an explicit order `rounding_adjustment`. Prices are VAT-inclusive.
- A ready-stock Product Sale has an explicit sale price and UTC sales window. A Variant-targeted sale takes precedence over a Product-wide sale. A sale price must be below the ordinary Resolved Variant Price.
- Ready-stock checkout resolves the active Product Sale on the server and snapshots that unit price on the Order Item. Coupons apply after Product Sale pricing. Drop preorder prices do not inherit ready-stock Product Sales.
- Product Content Sections are ordered storefront blocks owned by one Product. Reordering must provide every current section exactly once; partial, duplicate, or cross-Product reorder requests are rejected.
- Product Specifications are optional ordered descriptive facts owned by one Product. Labels are unique per Product after case-insensitive trimming; specifications do not generate variants, affect activation, or act as shared category definitions.
- Storefront Collections curate ordered ready-stock Products for campaign and homepage presentation without changing fulfilment mode or reserving inventory. Only active, in-window Collections are public; inactive Products are omitted, while sold-out active Products remain visible.
- Homepage Sections control the copy, visibility, and order of built-in and curated storefront sections below the fixed hero. Empty sections are omitted publicly.
- Storefront Announcements are global, ordered promotional messages. Every enabled announcement inside its optional UTC schedule is public; action label and URL are both present or both absent.
- The singleton Business Profile is the source for public business identity and financial-document issuer identity. Its Business Address does not imply a pickup location. Trade Licence Number is distinct from tax identification, and only enabled ordered Business Social Links are public.

## Storefront Communications

- Email Subscription is independent of Customer identity and unique by normalized lowercase email.
- Subscribe, unsubscribe, and reactivate actions create append-only consent events. Public signup is idempotent, and reactivation requires fresh consent evidence.
- Public subscription responses do not reveal whether an email already exists. Unsubscribe tokens are opaque.
- Subscriber access and audited export require `subscribers.manage`; routine deletion and campaign delivery are deferred.
- Public subscription and support writes have strict body limits, generic existence-safe responses, and per-IP rate limits.

## Support Rules

- Support Requests cover only `general`, `account`, `order`, `payment`, `delivery`, and `return`; Custom Requests, Bulk Requests, and Social Leads remain distinct.
- Lifecycle is `open -> in_progress -> waiting_for_customer -> resolved -> closed`; resolved or closed requests may reopen. Invalid requests become `rejected` with `spam`, `duplicate`, `out_of_scope`, or `abusive` disposition.
- Customers cannot choose priority. Staff with `support.manage` own assignment, priority, status, optional next follow-up, append-only internal notes, and append-only manual Support Contact Events.
- Guest order numbers are claims, not verified relationships. An Order auto-links only when an authenticated Customer owns it; staff verify other claims.
- Customer responses expose submitted details and current status only. Assignee, priority, rejection disposition, internal notes, and contact events remain operational.
- Normal administration never deletes Support Requests. Attachments, automated replies, customer conversation threads, and SLA calculations are deferred.

## 3. Drop / Preorder Rules

A drop is a limited preorder campaign.

Drop lifecycle:

```text
draft -> scheduled -> live -> closing_soon -> closed -> production_pending -> in_production -> fulfilled -> archived
```

Preorder rules:

- Customer must see preorder close date before checkout.
- Customer must see estimated production/delivery window before checkout.
- Preorders require advance or full payment.
- Unpaid preorders are not included in production unless an admin approves.
- After a drop closes, admin exports paid size/color breakdown for production.
- Production starts after the drop closes, not when each customer orders.

## 4. Ready-Stock Rules

Ready-stock orders are fulfilled from inventory ledgers, not from cart holds.

```text
available_stock = max(0, on_hand_quantity - reserved_quantity)
```

Inventory facts:

- Every on-hand change is an immutable, location-aware **inventory movement**.
- Every confirmed stock order item has a persistent **stock reservation**.
- Variant balances are transactional cached projections; reconciliation reports discrepancies and never silently repairs them.
- Truthful on-hand may fall below reserved (shortage). Shortages block new allocation and require explicit admin resolution.

Order flow:

```text
checkout (pending_confirmation, no reservation)
  -> confirm (reserve all stock items; delivery = ready)
  -> dispatch (consume reservations + on-hand; delivery = dispatched)
  -> deliver (delivery = delivered)
  -> complete when payment settled
```

Rules:

- Ready-stock checkout supports guests and authenticated customers. Pending orders reserve nothing. A guest receives a signed, order-specific view credential valid for one hour. The storefront keeps it in an HTTP-only cookie and sends it as a bearer token to `GET /orders/view/:id`.
- Unpaid or rejected pending ready-stock checkouts expire after a configurable window (default 24 hours). Verified payments and transfers awaiting review prevent expiry. Staff handle these orders.
- Notes preserve all financial terms. Pricing changes require an unpaid or rejected order with no active transfer, verified payment, issued document or locked preorder terms. Manual discounts, coupons, shipping discounts and rounding each apply once. A quote expires within ten minutes or earlier when its sale or coupon ends.
- Receipt balances reflect invoice credits and net verified payments. Already issued snapshots are immutable.
- Confirmation validates payment-plan rules: COD becomes `cod_pending`; prepaid plans must already be paid.
- Confirmation commercially locks items, quantities, address, and pricing.
- Cancel before dispatch releases reservations. After dispatch, goods use item-and-quantity **returns**.
- Return dispositions: `sellable`, `damaged`, `rejected`. Only sellable accepted units return to stock.
- Exchanges are a linked return plus a replacement order.
- Delivery charges are non-refundable after dispatch except an explained admin override.
- Stock- and money-affecting commands require idempotency keys.

## 5. Custom Order Rules

Custom orders start as `custom_requests`, not normal checkout orders.

Custom flow:

```text
submitted -> reviewing -> quoted -> customer_approved -> advance_paid -> proof_sent -> proof_approved -> production_pending -> in_production -> ready_to_ship -> completed
```

Rules:

- Admin reviews feasibility and risk before quoting.
- No production before quote approval and advance payment.
- No production before design proof approval.
- Custom products are not refundable/exchangeable after proof approval unless business/vendor error.
- Reject copyright-risk, offensive, political/religious-sensitive, or legally unsafe requests.

## 6. Bulk Order Rules

Bulk orders start as `bulk_requests`, not normal checkout orders.

Bulk flow:

```text
inquiry_submitted -> requirements_collection -> quote_sent -> approved -> advance_paid -> size_breakdown_locked -> production_pending -> in_production -> ready_for_delivery -> completed
```

Rules:

- Require quantity, deadline, design/reference, delivery location, and size breakdown before production.
- Require written quote and advance payment.
- Production starts only after specs and size breakdown are locked.
- Delivery/pickup terms must be agreed before production.

## 7. Payment Rules

Payment is ledger-first: rows on `payments` are the financial source of truth. Order `payment_status` and `amount_due` are cached projections.

Supported methods:

| Method | Use |
|---|---|
| `cod` | Ready-stock COD after confirmation; settlement when courier payout is recorded. |
| `bkash_manual` | Advance/full payment submitted by customer and verified by admin. |
| `nagad_manual` | Advance/full payment submitted by customer and verified by admin. |
| `bank_transfer` | Optional for bulk/high-value orders later. |

Payment plans:

| Plan | Description |
|---|---|
| `cod_only` | Full amount collected by courier. |
| `full_prepaid` | Full amount paid before dispatch/production. |
| `advance_then_cod` | Advance paid manually, remaining collected by COD. |
| `advance_then_manual` | Advance and remaining both paid manually. |
| `manual_full` | Full manual payment by bKash/Nagad/bank. |

Rules:

- Payments belong to orders; refunds may reference a parent payment.
- Transaction ID / external reference submission does not by itself mean payment is verified.
- Admin verification (or admin-recorded settlement) produces a verified/completed payment fact.
- Refunds cannot exceed verified receipts and require cancellation, accepted return quantities, or an explained correction.
- COD is not final revenue until courier payout is recorded as a verified payment.
- Preorder/custom/bulk orders require advance or full payment before production.
- Money amounts are poisha; settlement totals on orders use nearest-taka half-up rounding.

## Financial Document Rules

- An Invoice states the full Order value and current due amount; it is never proof of payment.
- A Preorder Invoice is issued atomically with submission. A Ready Stock Invoice is issued atomically with admin confirmation.
- A Receipt is issued atomically for each verified customer payment, including courier-confirmed COD collection. Courier payout is a separate settlement stage and creates no customer Receipt.
- Cancelling an unpaid, unconfirmed Preorder voids its Invoice. Cancelling or adjusting a confirmed or paid Order preserves the Invoice and creates a Credit Note.
- A verified refund creates both the required Invoice correction and a Refund Receipt.
- Issued documents are immutable snapshots. Corrections use status events and linked documents rather than editing or deleting history.
- Document numbers are independent yearly sequences: `TM-INV`, `TM-RCP`, `TM-CRN`, and `TM-RFR`.
- Documents use BDT, English, Asia/Dhaka presentation, and VAT-inclusive prices. Tax-invoice behavior remains disabled until separately designed.
- Issuance is blocked until the singleton Business Profile has a trading name, address, and phone.
- Document issuance and its outbox event must commit in the same database transaction as the triggering business command.

## 8. Delivery Rules

Delivery is a separate lifecycle from commercial order status. Ready-stock uses a provider-neutral delivery record.

Ready-stock delivery lifecycle:

```text
ready -> dispatched -> delivered
                  \-> returned (via return workflow)
```

Order-level `delivery_status` may still show denormalized values such as `not_ready`, `ready_for_shipment`, `shipped`, `delivered`, `returned` for list filters; the `deliveries` table is the command source of truth for ready-stock.

Rules:

- Each ready-stock confirmation creates one delivery record (`ready`).
- Dispatch is whole-order: consumes all reservations and on-hand stock atomically.
- Courier-specific booking states and API sync are deferred; admin may store provider/reference later.
- Failed-delivery reason tracking remains a product requirement for future courier work; it is not yet a first-class ready-stock command.
- COD collection and payout are payment-ledger events, not only delivery fields.
- Repeat failed-delivery customers may require advance payment next time.

## 9. Order State Rules

Order, payment, and delivery statuses are separate. Explicit commands replace free-form status mutation for ready-stock. See [ADR 0006](adr/0006-separate-order-delivery-and-payment-lifecycles.md).

Order commercial statuses:

```text
pending_confirmation
confirmed
processing
production_pending
in_production
ready_to_ship
shipped
delivered
completed
cancelled
returned
partially_returned
refunded
```

Payment summary statuses (projection):

```text
unpaid
pending_verification
advance_paid
partially_paid
paid
cod_pending
cod_collected
cod_payout_pending
cod_received
rejected
refunded
partially_refunded
```

Delivery record statuses (ready-stock):

```text
ready
dispatched
delivered
returned
```

Completion:

- Automatic only after delivery is `delivered` and payment is financially settled (`paid` or `cod_received`).
- Returns may be partial; order may become `partially_returned` or `returned` after inspection.

## 10. Customer Rules

- Preorder checkout requires an active customer account. An edited recipient phone belongs to the order and leaves the account identity unchanged.
- During payment verification a customer preorder cancellation returns HTTP 202 with `cancellation_pending` until the payment decision resolves it. A repeated request reuses the open request.
- Ready preorders with a verified advance can ship with the remaining amount due by COD. Other plans require full payment before dispatch. Delivery and settlement together complete the preorder.
- Phone remains mandatory operational contact data. Email verification does not verify the phone.
- Phone OTP authenticates existing customers only and never creates or claims an unknown customer.
- Password reset invalidates all earlier customer sessions; registration and recovery codes are short-lived, rate-limited, digested, and single-use.
- Store both raw and normalized phone numbers.
- Orders must keep customer snapshot fields even if customer profile changes later.
- Normalize Bangladesh phone numbers to one canonical format, preferably `+8801XXXXXXXXX`.

## 11. Admin Rules

Every operational row should have:

- status
- assigned staff user where useful
- next action visible in admin UI

Named admin permissions protect sensitive ready-stock actions (one authorized admin is enough):

| Permission | Protects |
|---|---|
| `catalog.manage` | Categories, products, options, images, inventory overview reads as wired |
| `inventory.adjust` | Inventory adjustments and reconciliation |
| `orders.manage` | Order CRUD and lifecycle commands (confirm, cancel, dispatch, deliver, returns) |
| `payments.manage` | Record payment and refund |

Admin must be able to filter by:

- order status
- payment status
- delivery status
- order type
- drop
- source platform
- customer phone
- inventory stock filters (out, low, available, shortage)

Sensitive actions should create lifecycle transitions and outbox events:

- payment settlement / refund
- order confirmation, cancellation, dispatch, deliver
- return request / inspection / exchange link
- inventory movements

## 12. Source Attribution Rules

Since social media drives demand, orders should store attribution when available:

- source platform
- source reference/post URL
- UTM source
- UTM medium
- UTM campaign

This data is optional but should not be lost when available.

## 13. MVP Non-Goals

Do not build these first:

- loyalty system
- full courier API integration / multi-hop courier statuses
- payment gateway integration
- marketplace/multi-vendor logic
- online T-shirt design editor
- fully automated AI replies
- multi-warehouse WMS (single default location is enough; records stay location-aware)

Customer product/service reviews are implemented as a separate module and are not a blocker for ready-stock.

Core commerce foundation (ready-stock complete target):

```text
hierarchical categories + product options/variants + inventory ledgers
+ drops + guest ready-stock and authenticated checkout + order/delivery/payment lifecycles
+ returns + admin permissions + transactional outbox
```

Still deferred after ready-stock:

```text
custom/bulk request fulfillment, production batches, courier API, outbox worker consumers
```
