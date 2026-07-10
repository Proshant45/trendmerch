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
- A `product_variant` is the purchasable size/color/type combination.
- A `product_design` is the design/artwork concept and can be reused across products.
- Product variants are unique by:

```text
product_id + tshirt_type + size + color_name
```

Product availability:

- Ready-stock availability comes from variant stock.
- Preorder availability comes from membership in a live drop.
- Custom and bulk products are request/quote flows, not normal checkout products.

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

Ready-stock orders can be fulfilled from available variant stock.

```text
available_stock = stock_quantity - reserved_quantity
```

Rules:

- Do not reserve stock in cart.
- Reserve stock only after order confirmation or payment/COD confirmation.
- If order is cancelled before shipping, release reserved quantity.
- When shipped/sold, reduce both stock and reserved quantity.
- COD ready-stock orders require phone/address confirmation before dispatch.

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

Payment is manual-first.

Supported methods:

| Method | Use |
|---|---|
| `cod` | Mainly ready-stock orders after confirmation. |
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

- Transaction ID submission does not mean payment is verified.
- Admin must verify manual payment before marking it verified.
- Transaction IDs should be unique per payment method.
- COD is not final revenue until courier payout is received.
- Preorder/custom/bulk orders require advance or full payment before production.

## 8. Delivery Rules

Delivery is manual courier workflow first.

Delivery lifecycle:

```text
not_ready -> ready_to_ship -> courier_booked -> picked_up -> in_transit -> out_for_delivery -> delivered
```

Failure statuses:

```text
delivery_failed -> return_initiated -> returned_to_sender
```

Rules:

- Each shippable order gets one delivery record in MVP.
- Admin chooses courier and saves tracking ID manually.
- Tracking ID is required before customer-facing shipped update.
- Failed delivery reason must be recorded.
- COD orders must track COD collection and payout status.
- Repeat failed-delivery customers may require advance payment next time.

## 9. Order State Rules

Order, payment, and delivery statuses are separate.

Do not encode payment state only in `order_status`.

Recommended order statuses:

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
refunded
```

Payment summary statuses:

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
```

Delivery statuses:

```text
not_ready
ready_to_ship
courier_booked
picked_up
in_transit
out_for_delivery
delivered
delivery_failed
return_initiated
returned_to_sender
lost_or_damaged
cancelled
```

## 10. Customer Rules

- Checkout requires a Customer Account authenticated through phone-number OTP verification.
- Customer phone number is the main identity.
- Store both raw and normalized phone numbers.
- Orders must keep customer snapshot fields even if customer profile changes later.
- Normalize Bangladesh phone numbers to one canonical format, preferably `+8801XXXXXXXXX`.

## 11. Admin Rules

Every operational row should have:

- status
- assigned staff user where useful
- next action visible in admin UI

Admin must be able to filter by:

- order status
- payment status
- delivery status
- order type
- drop
- source platform
- customer phone

Sensitive actions should create audit/status history entries:

- payment verification/rejection
- refund approval
- order cancellation
- delivery failure
- production batch creation
- status overrides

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
- review system
- full courier API integration
- payment gateway integration
- marketplace/multi-vendor logic
- online T-shirt design editor
- fully automated AI replies
- advanced warehouse inventory

Build the core commerce foundation first:

```text
products + variants + drops + orders + payments + deliveries + custom/bulk requests + production batches
```
