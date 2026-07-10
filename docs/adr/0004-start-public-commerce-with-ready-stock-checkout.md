# ADR 0004: Start Public Commerce With Ready Stock Checkout

> Authentication note: the guest-checkout portions of this decision are superseded by [ADR 0005](0005-authenticated-only-customer-checkout.md). The pricing, stock, delivery-zone, and confirmation decisions remain current.

## Status

Accepted

## Context

TrendMerch now has admin auth, catalog, drops, and admin order creation, but the current API does not expose the customer-facing ecommerce path needed to sell ready-stock products. The business is social-commerce-first in Bangladesh, where COD and phone/address confirmation are part of the initial operating model.

## Decision

Start public commerce with a narrow Ready Stock Checkout MVP.

Public customers will be able to browse active ready-stock-capable products, view product detail by slug, submit a guest ready-stock checkout, and later look up the order with order number plus phone number. Checkout will support multiple ready-stock variants across multiple products, but no persisted cart and no cart stock reservation.

The backend owns all pricing. Public checkout sends variant IDs, quantities, customer/contact/delivery fields, delivery zone, optional customer notes, and optional source attribution. The backend derives products from variants, requires active product + active variant + positive available stock, calculates item totals, and calculates delivery charge from the selected Delivery Zone.

The first Delivery Zones are `inside_dhaka` and `outside_dhaka`, with default charges of ৳80 and ৳130 respectively. Delivery Zone is stored explicitly on orders so the selected pricing bucket remains visible even if district text or future delivery prices change.

Ready Stock Checkout MVP is COD-only. A new public order starts as `pending_confirmation` with `payment_status = unpaid`. Stock is reserved only when admin confirms the order. On successful confirmation of a COD ready-stock order, the system should automatically move payment status to `cod_pending`. If stock reservation fails during confirmation, the order remains `pending_confirmation` and the admin receives an insufficient stock error.

Public checkout returns a small customer-facing confirmation response. Public order lookup returns customer-facing order details but not the full street address.

## Consequences

Benefits:

- creates the first real customer ecommerce loop without waiting for payment gateway, courier integration, or customer accounts
- preserves the existing no-cart-reservation rule and admin confirmation workflow
- keeps public contracts narrower than admin contracts
- avoids frontend price tampering by calculating product and delivery totals on the backend

Costs:

- two customers can submit pending orders for the last available unit; admin confirmation remains the final stock gate
- manual payment/prepaid flows are deferred until a real payments workflow exists
- preorder/drop public commerce remains a separate future feature because it needs advance/full payment and production timeline rules
