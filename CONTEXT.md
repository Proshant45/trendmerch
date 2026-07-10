# TrendMerch

TrendMerch is a Bangladesh-focused social-commerce T-shirt platform. This glossary records the canonical business language used across backend, frontend, and operations.

## Language

### Catalog

**Product Catalog**:
The collection of sellable product information: categories, size charts, product designs, products, variants, and product images.
_Avoid_: Product management, inventory catalog

**Category**:
A required storefront grouping used to organize products for navigation and filtering.
_Avoid_: Collection, menu group

**Size Chart**:
An optional reusable measurement chart for a T-shirt type or product fit.
_Avoid_: Measurement table, sizing guide

**Product Design**:
The artwork or design concept that can be reused across products.
_Avoid_: Artwork row, graphic

**Design Risk Level**:
The business risk classification for a product design before it becomes broadly sellable.
_Avoid_: Safety score, moderation status

**Product**:
The public sellable item shown to customers.
_Avoid_: Item, listing

**Product Image**:
A customer-facing visual representation of a product used in catalog browsing, product detail, and merchandising.
_Avoid_: File upload, asset blob

**Product Status**:
The publication state of a product: draft, active, paused, or archived.
_Avoid_: Active flag, visibility flag

**Product Variant**:
The purchasable size, color, and T-shirt type combination for a product.
_Avoid_: SKU item, option

**Resolved Variant Price**:
The customer-facing price for a product variant, using the variant price override when present and otherwise the product base price.
_Avoid_: Final price, computed price

**T-Shirt Type**:
The controlled fit/type classification for a variant, such as regular, oversized, or drop shoulder.
_Avoid_: Product style, fit label

**Size**:
The controlled size value for a product variant.
_Avoid_: Measurement, dimension

**Color Name**:
The merchandising name for a variant color, optionally paired with a hex color for storefront swatches.
_Avoid_: Color code, shade

**Available Stock**:
The ready-stock quantity available for new confirmed orders, calculated as stock quantity minus reserved quantity.
_Avoid_: Inventory balance, stock count

### Drops and Orders

**Drop**:
A limited preorder campaign with its own products, close date, payment rule, and production timeline.
_Avoid_: Campaign, launch

**Preorder**:
A customer purchase tied to a drop, where production starts after the drop closes and required payment is verified or owner-approved.
_Avoid_: Backorder, reservation

**Ready Stock**:
Product quantity already available for confirmation and dispatch without waiting for drop production.
_Avoid_: Inventory-first product, warehouse stock

**Ready Stock Checkout**:
The authenticated customer workflow for ordering ready-stock product variants before admin confirmation and Stock Reservation.
_Avoid_: Guest checkout, cart checkout, stock purchase flow

**Order**:
A commercial commitment to supply items to a customer, created through checkout, admin entry, social/offline intake, or after an approved custom or bulk request.
_Avoid_: Purchase, transaction

**Order Type**:
The business route that governs an order: ready-stock, preorder, custom, bulk, or manual.
_Avoid_: Channel, fulfillment mode

**Order Item**:
A purchased line in an order with product and variant details preserved as they were at order time.
_Avoid_: Cart item, order row

**Stock Reservation**:
Ready stock held for a confirmed or payment-confirmed order before dispatch, cancellation, or sale completion.
_Avoid_: Cart hold, inventory lock

### Request and Quote Workflows

**Custom Request**:
A single-customer design request that must be reviewed, quoted, paid in advance, and proof-approved before production.
_Avoid_: Custom order, normal checkout

**Bulk Request**:
A group, event, or team request whose requirements, quote, advance payment, and size breakdown must be locked before production.
_Avoid_: Bulk order, wholesale order

**Quote**:
The business offer sent to a customer for custom or bulk work, including price and advance requirement.
_Avoid_: Estimate, invoice

**Design Proof**:
The customer-facing proof of a custom design that must be approved before production begins.
_Avoid_: Mockup, artwork file

### Payments and Delivery

**Manual Payment**:
A customer-submitted bKash, Nagad, or bank payment that requires admin verification.
_Avoid_: Online payment, gateway payment

**Payment Verification**:
The admin decision that a submitted manual payment is valid and can affect order or production readiness.
_Avoid_: Payment success, transaction submission

**Payment Plan**:
The agreed way an order will be paid, such as COD-only, full prepaid, advance then COD, or advance then manual payment.
_Avoid_: Payment method

**COD**:
Cash on delivery, where money is collected through the courier workflow and is not final revenue until courier payout is received.
_Avoid_: Paid order, cash payment

**Delivery**:
The courier fulfillment workflow for a shippable order, including booking, tracking, delivery, failure, and return states.
_Avoid_: Shipping, shipment

**Delivery Zone**:
The delivery pricing bucket selected for an order, starting with inside Dhaka and outside Dhaka.
_Avoid_: Delivery category, shipping zone

**Delivery Failure**:
A failed courier delivery attempt that must record a reason and may affect future payment requirements for the customer.
_Avoid_: Return, cancellation

### Customers and Source

**Customer**:
A person or organization that places orders or submits custom or bulk requests.
_Avoid_: Buyer, client, user

**Phone Number Identity**:
The normalized Bangladesh phone number used to recognize a customer when guest checkout is allowed.
_Avoid_: Login identity, account ID

**Customer Snapshot**:
Customer contact and delivery details preserved on an order so the historical order remains accurate if the customer profile changes later.
_Avoid_: Profile copy, denormalized customer

**Source Attribution**:
Optional information about where demand came from, such as social platform, post URL, referral note, or campaign parameters.
_Avoid_: Analytics data, tracking metadata

**Social Lead**:
An inbound social message or expression of interest that may convert into an order, custom request, or bulk request.
_Avoid_: Chat message, support ticket

### Production and Operations

**Production Batch**:
A grouped production run for drop, custom, bulk, or restock work with locked quantities and vendor coordination.
_Avoid_: Manufacturing job, purchase order

**Vendor**:
An external production partner that can manufacture or finish T-shirts for TrendMerch.
_Avoid_: Supplier, factory

**Admin User**:
A backend operator account used by people who manage catalog, orders, payments, delivery, production, support, and operations.
_Avoid_: Staff user, operator account

**Customer Account**:
A customer login backed by phone number OTP verification, enabling authenticated checkout and order history.
_Avoid_: Customer auth, buyer login

**One-Time Password (OTP)**:
A short-lived 6-digit code sent to a customer's phone number to verify identity during login.
_Avoid_: Verification code, PIN, auth code
