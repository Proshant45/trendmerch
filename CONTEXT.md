# TrendMerch

TrendMerch is a Bangladesh-focused social-commerce T-shirt platform. This glossary records the canonical business language used across backend, frontend, and operations.

## Language

### Catalog

**Product Catalog**:
The collection of sellable product information: categories, size charts, product designs, products, variants, and product images.
_Avoid_: Product management, inventory catalog

**Category**:
A node in the hierarchical storefront taxonomy used to organize products for navigation and filtering; a Category may have one parent and any number of descendants, but cycles are forbidden.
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

**Product Activation**:
The transition that makes a Product storefront-ready, requiring an active Category, at least one active Product Variant, a primary Product Image, and valid resolved prices; stock availability is not an activation requirement.
_Avoid_: Product availability, product creation

**Product Variant**:
The purchasable combination of a Product's Option Values, with its own SKU, price, status, and inventory identity; a Product without configurable options has one default Product Variant.
_Avoid_: SKU item, option

**Product Option**:
An ordered configurable dimension of a Product, such as size, color, material, or style.
_Avoid_: Variant type, attribute

**Option Value**:
An ordered allowed value within a Product Option, such as medium, black, cotton, or oversized.
_Avoid_: Variant value, attribute value

**Variant Generation**:
The creation and reconciliation of Product Variants from the Cartesian combinations of a Product's Option Values.
_Avoid_: SKU generation, option creation

**SKU**:
The globally unique, immutable operational identifier assigned to a Product Variant for inventory handling, labels, and reconciliation.
_Avoid_: Variant label, product code

**Product Code**:
The immutable short identifier used as the stable prefix when generating SKUs for a Product's variants.
_Avoid_: Product slug, SKU

**Resolved Variant Price**:
The customer-facing price for a product variant, using the variant price override when present and otherwise the product base price.
_Avoid_: Final price, computed price

**Available Stock**:
The ready-stock quantity available for new confirmations, calculated as the greater of zero or On-hand Stock minus Reserved Stock.
_Avoid_: Inventory balance, stock count

**On-hand Stock**:
The physical sellable quantity currently controlled by TrendMerch, including units already reserved for confirmed orders.
_Avoid_: Stock quantity, available stock

**Reserved Stock**:
The portion of On-hand Stock allocated to confirmed orders but not yet dispatched.
_Avoid_: Held stock, sold stock

**Inventory Movement**:
An immutable record of a change to a Product Variant's On-hand Stock, including its quantity delta, business reason, time, and responsible actor or system operation.
_Avoid_: Stock edit, inventory update

**Stock Shortage**:
The operational condition where a Product Variant's Reserved Stock exceeds its truthful On-hand Stock and one or more reservations require resolution.
_Avoid_: Negative stock, out of stock

**Inventory Location**:
A physical or logical place where On-hand Stock is controlled and against which Inventory Movements and Stock Reservations are recorded.
_Avoid_: Warehouse field, stock source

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

**Order Confirmation**:
TrendMerch's acceptance of a ready-stock order after its payment-plan requirements and stock availability have been satisfied, causing its stock to be reserved.
_Avoid_: Order approval, payment confirmation

**Order Expiry**:
The automatic cancellation of an unconfirmed ready-stock checkout Order after its confirmation window ends; it has no inventory effect because no stock was reserved.
_Avoid_: Reservation expiry, order rejection

**Stock Reservation**:
Ready stock held for a confirmed or payment-confirmed order before dispatch, cancellation, or sale completion.
_Avoid_: Cart hold, inventory lock

**Dispatch**:
The handoff of a ready-stock order to delivery, when its Reserved Stock is consumed and the units leave TrendMerch's controlled inventory.
_Avoid_: Order completion, stock release

**Return-to-stock**:
The inventory action that restores a returned unit to On-hand Stock only after TrendMerch physically receives and accepts it as sellable.
_Avoid_: Delivery return, automatic restock

**Return**:
A workflow for receiving and assessing a specified quantity from an Order Item after dispatch; an Order's partial or full return outcome is derived from its returned item quantities.
_Avoid_: Order cancellation, automatic refund

**Return Disposition**:
The inspection outcome for returned units: sellable, damaged, or rejected; only sellable units qualify for Return-to-stock.
_Avoid_: Return status, stock condition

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

**Money**:
A BDT amount stored and calculated as integer poisha; customer payment and refund settlement is rounded to whole taka.
_Avoid_: Float amount, integer taka

**Rounding Adjustment**:
The explicit difference between a poisha-precise calculated amount and its nearest-taka, half-up settlement amount.
_Avoid_: Hidden rounding, decimal remainder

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

**Admin Permission**:
A named authorization capability that allows an Admin User to perform a sensitive catalog, inventory, order, or payment operation.
_Avoid_: Admin access, login role

**Customer Account**:
A customer login backed by phone number OTP verification, enabling authenticated checkout and order history.
_Avoid_: Customer auth, buyer login

**One-Time Password (OTP)**:
A short-lived 6-digit code sent to a customer's phone number to verify identity during login.
_Avoid_: Verification code, PIN, auth code
