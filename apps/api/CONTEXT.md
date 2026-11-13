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

**Selling Mode**:
The single customer-facing route through which a Product is currently purchasable: ready stock, preorder, or unavailable; a Product cannot be offered as ready stock and preorder at the same time.
_Avoid_: Product type, fulfillment type, stock product, preorder product

**Product Option**:
An ordered configurable dimension of a Product, such as size, color, material, or style.
_Avoid_: Variant type, attribute

**Product Specification**:
An ordered descriptive label and plain-text display value owned by one Product; labels are unique within that Product and specifications do not create purchasable variations.
_Avoid_: Product option, content section, shared specification definition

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

**Product Sale**:
A scheduled ready-stock price reduction targeting either a Product or one Product Variant. A Variant-targeted Product Sale takes precedence over a Product-wide Product Sale, and its price is snapshotted at checkout before coupon evaluation.
_Avoid_: Price override, coupon, Drop price

**Product Offer**:
The storefront pricing presentation resolved for a Product Variant at a point in time, including price, compare-at price, discount, label, and sale end when a Product Sale applies.
_Avoid_: Base price, coupon result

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

**Invoice**:
An immutable numbered statement of an Order's full commercial value and amount due. A Preorder Invoice is issued on submission; a Ready Stock Invoice is issued on admin confirmation. It is not proof of payment.
_Avoid_: Receipt, payment confirmation, due receipt

**Receipt**:
An immutable numbered acknowledgement of one verified customer payment or COD collection. Courier payout is settlement with TrendMerch and does not create a customer Receipt.
_Avoid_: Invoice, payment request, courier settlement receipt

**Credit Note**:
An immutable numbered document that reduces or reverses a previously issued Invoice after a confirmed or paid Order is cancelled or adjusted.
_Avoid_: Edited invoice, refund receipt

**Refund Receipt**:
An immutable numbered acknowledgement that a verified refund payment was made to the customer. It is distinct from the Credit Note that corrects the invoiced amount.
_Avoid_: Credit note, cancelled invoice

**Drop**:
A limited preorder campaign with its own products, close date, payment rule, and production timeline.
_Avoid_: Campaign, launch

**Drop Product**:
A reusable catalog Product selected for sale through a Drop; it may be created during Drop preparation but does not belong exclusively to that Drop. A Product may participate in multiple Drops over time, but their preorder windows cannot overlap; while one is active, the Product is not also offered as Ready Stock.
_Avoid_: Preorder product, drop-only product, duplicate product

**Drop Variant**:
An active Product Variant explicitly selected for preorder within a Drop, with a price and required advance resolved from optional Drop or catalog defaults while drafting and snapshotted when scheduled. Selecting a Drop Product does not automatically make all of its variants available unless the admin chooses them all.
_Avoid_: Drop SKU, preorder SKU, drop option

**Required Advance**:
The verified upfront amount needed to confirm a preorder line, defined per Drop Variant with an optional Drop default and preserved with the Order Item's commercial terms.
_Avoid_: Partial payment, deposit field, Drop-wide multiplication

**Preorder Promotion Eligibility**:
The explicit permission for a promotion to apply to preorder demand, optionally limited to particular Drops or Products; a preorder discount does not reduce Required Advance unless its terms explicitly say so.
_Avoid_: Universal coupon, automatic Drop discount, price override

**Drop Activation**:
The transition that makes a Drop customer-orderable and switches each of its Drop Products to preorder Selling Mode; selecting a Product for a draft or scheduled Drop does not activate its preorder offer.
_Avoid_: Product activation, drop publication, scheduling

**Drop Readiness**:
The condition required to schedule or activate a Drop: its sales and delivery windows, payment terms, Products, selected Variants, and prices are complete and valid, its selected catalog entries are storefront-ready, and none conflicts with another Drop window.
_Avoid_: Draft validation, publish validation, completeness flag

**Drop Catalog Commitment**:
The protection a scheduled or live Drop places on its selected Products and Variants, preventing catalog changes that would invalidate its promised preorder offer until the selection or Drop is explicitly changed.
_Avoid_: Database lock, inventory reservation, product ownership

**Drop Sales Window**:
The interval from a Drop's opening time through its closing time during which its Drop Variants are preorderable; its boundaries automatically activate and close the Drop, and a closed window never reopens to new demand. “Closing soon” is only a label derived from the approaching close time.
_Avoid_: Campaign duration, active dates, closing-soon status

**Drop Terms**:
The Drop's selected Products and Variants, prices, payment requirements, sales window, and delivery promise. Terms are materialized when scheduled and may change only through an intentional validated edit; they become commercially locked at Drop Activation, after which promise changes require an explicit audited operation.
_Avoid_: Drop settings, campaign configuration, editable fields

**Drop Finalization**:
The audited decision after a Drop closes that resolves pending demand and Production Minimums, locks confirmed quantities by Drop Variant, handles ineligible preorder lines and their financial consequences, and makes the Drop ready for production.
_Avoid_: Drop closing, production start, order export

**Preorder**:
A customer Order for Drop Variants whose production begins after the Drop closes; submission records demand, while confirmation determines whether it is included in production.
_Avoid_: Backorder, reservation

**Pending Preorder**:
A submitted Preorder awaiting commercial confirmation; it is visible to the customer and admins but does not count toward the Drop threshold or production quantity.
_Avoid_: Pending-payment order, reserved preorder, unconfirmed sale

**Confirmed Preorder**:
A Preorder whose required payment has been verified or whose production eligibility has been explicitly approved by an Admin User; it counts toward the Drop threshold and production quantity.
_Avoid_: Paid order, completed preorder, reserved stock

**Production Minimum**:
The minimum confirmed quantity required to produce one Drop Product, aggregated across its selected Drop Variants; an Admin User may explicitly approve production below that minimum.
_Avoid_: Drop-wide minimum, sales target, variant stock

**Partial Preorder Cancellation**:
The cancellation of ineligible Order Items from a Preorder while eligible items remain committed; its financial outcome is recalculated without erasing the original terms or cancellation reason.
_Avoid_: Whole-order cancellation, item deletion, order edit

**Preorder Cancellation**:
The withdrawal of preorder demand before production: customers may cancel during the live Drop window, payment awaiting verification requires a cancellation request, and post-close exceptions require Admin User approval before production starts.
_Avoid_: Drop cancellation, return, item deletion

**Preorder Checkout**:
The authenticated workflow for ordering Drop Variants from one live Drop; the server derives their Products, prices, payment requirements, and preorder eligibility rather than accepting those facts from the customer.
_Avoid_: Generic order creation, drop order form, client-declared preorder

**Preorder Cart Boundary**:
The rule that one Preorder contains items from exactly one Drop and no Ready Stock; a customer-facing mixed cart is checked out as separate Orders with their own terms and delivery promises.
_Avoid_: Mixed-fulfillment order, multi-Drop order, combined shipment promise

**Ready Stock**:
Product quantity already available for confirmation and dispatch without waiting for drop production.
_Avoid_: Inventory-first product, warehouse stock

**Ready-Stock Restoration**:
The explicit admin decision after Drop Finalization to return a Product to ready-stock Selling Mode after verifying its Available Stock; Drop closing or production progress never republishes it automatically.
_Avoid_: Automatic reactivation, surplus receipt, Drop completion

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

**Confirmed Order Value**:
The total commercial value of accepted Orders, excluding Orders that are pending acceptance or cancelled. It is attributed to the Order's confirmation time using Asia/Dhaka calendar boundaries.
_Avoid_: Revenue, cash received, gross sales

**Net Settled Receipts**:
Money settled to TrendMerch through verified non-COD payments and received courier payouts, minus completed refunds; COD collection before courier payout is excluded. It is attributed to the settlement ledger event's time using Asia/Dhaka calendar boundaries.
_Avoid_: Revenue, order value, customer collections

**Operational Queue**:
A live group of records that require or may soon require staff action, organized across orders and payments, fulfilment and delivery, drops and production, inventory and catalog, or customers and support. Healthy zero-count work is collapsed so active risk remains prominent.
_Avoid_: Analytics metric, navigation list, report

**Rounding Adjustment**:
The explicit difference between a poisha-precise calculated amount and its nearest-taka, half-up settlement amount.
_Avoid_: Hidden rounding, decimal remainder

**Manual Payment**:
A customer-submitted bKash, Nagad, or bank payment that requires admin verification.
_Avoid_: Online payment, gateway payment

**Timely Payment Attempt**:
A preorder payment attempt submitted before the Drop closes; it remains eligible for verification during reconciliation and blocks Drop Finalization until resolved.
_Avoid_: Verified-before-close payment, late admin review, automatic expiry

**Payment Correction Window**:
A Drop-defined, pre-advertised period after closing—24 hours by default—to replace a rejected Timely Payment Attempt for the same Pending Preorder; it cannot create new demand or change quantities and blocks finalization until resolved or expired.
_Avoid_: Late payment, Drop reopening, new payment window

**Payment Verification**:
The admin decision that a submitted manual payment is valid and can affect order or production readiness.
_Avoid_: Payment success, transaction submission

**Refund Obligation**:
The verified amount TrendMerch owes after a cancellation or adjustment; it remains financially unsettled until an actual refund is recorded and verified in the Payment lifecycle.
_Avoid_: Completed refund, cancelled payment, automatic repayment

**Payment Plan**:
The Drop-defined timing for settling a Preorder: full prepaid, advance then pre-delivery payment, or advance then COD; the customer chooses a permitted Payment Method but does not choose different payment timing.
_Avoid_: Payment method, customer-selected plan, payment rule

**COD**:
Cash on delivery, where money is collected through the courier workflow and is not final revenue until courier payout is received.
_Avoid_: Paid order, cash payment

**Delivery**:
The courier fulfillment workflow for a shippable order, including booking, tracking, delivery, failure, and return states.
_Avoid_: Shipping, shipment

**Delivery Zone**:
The delivery pricing bucket selected for an order, starting with inside Dhaka and outside Dhaka.
_Avoid_: Delivery category, shipping zone

**Preorder Delivery Charge**:
The single delivery charge for one Preorder; partial cancellation preserves it while any line remains, and full cancellation before shipment removes it.
_Avoid_: Per-product shipping, batch delivery fee, non-refundable delivery fee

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

**Storefront Announcement**:
An ordered, optionally scheduled message shown globally in the storefront announcement bar, with an optional customer-facing destination.
_Avoid_: Site setting, banner text

**Email Subscription**:
A person's explicit consent to receive TrendMerch marketing and drop-announcement email at one address, retained until they unsubscribe.
_Avoid_: Newsletter response, customer notice, SMS subscription

**Business Social Link**:
An ordered public social or messaging destination owned by the singleton Business Profile and identified by its platform.
_Avoid_: Hardcoded social URL, campaign link

**Support Request**:
An inbound request for staff help with a general, account, order, payment, delivery, or return matter, optionally associated with a Customer or Order.
_Avoid_: Social lead, custom request, bulk request

**Support Contact Event**:
A timestamped record of a manual support contact attempt or completed interaction through a stated channel.
_Avoid_: Automated reply, internal note, customer notice

### Production and Operations

**Production Batch**:
A Vendor-oriented production run for drop, custom, bulk, or restock work with locked Variant quantities; one Drop may be executed through multiple Production Batches, and its production state summarizes their progress.
_Avoid_: Manufacturing job, purchase order

**Production Plan**:
The immutable output of Drop Finalization containing financially eligible quantities by Drop Variant, their preorder-line allocations, and Production Minimum decisions; Production Batches and Vendor exports derive from it, and corrections create audited revisions.
_Avoid_: Live order export, mutable quantity report, Production Batch

**Drop Production Completion**:
The point when every committed unit across a Drop's Production Batches has completed production; it does not mean that customer Orders have been shipped or delivered.
_Avoid_: Drop fulfillment, order completion, delivery completion

**Drop Archive**:
The removal of a production-complete Drop from active discovery and operational queues while retaining its read-only public page, commercial history, Orders, and audit records.
_Avoid_: Drop deletion, order completion, hidden history

**Drop Cancellation**:
The audited termination of a Drop before production begins, including the cancellation and financial resolution of affected preorder lines after activation; once production starts, failures are resolved through Production Batches and affected preorder lines instead.
_Avoid_: Batch failure, archive, closing early

**Preorder Allocation**:
The assignment of received, accepted production units directly to confirmed preorder Order Items; committed units do not become Available Stock, while genuine sellable surplus may enter On-hand Stock through inventory receipt.
_Avoid_: Stock reservation, preorder inventory, automatic restock

**Production Shortage**:
The condition where accepted produced quantity cannot satisfy confirmed preorder demand; allocation follows confirmation-time priority, and affected lines require an explicit replacement, substitution, or cancellation outcome.
_Avoid_: Stock shortage, overselling, silent quantity adjustment

**Production Surplus**:
Accepted produced quantity beyond confirmed preorder commitments; it remains outside Available Stock until explicitly received into inventory and never restores ready-stock Selling Mode by itself.
_Avoid_: Unallocated preorder stock, automatic restock, free inventory

**Production Batch Failure**:
A recorded inability to complete some or all committed quantities in a Production Batch; it keeps the Drop's production unresolved until every affected unit has replacement, substitution, or cancellation treatment.
_Avoid_: Drop cancellation, production completion, inventory shortage

**Preorder Substitution**:
A proposed replacement for an unavailable Drop Variant that becomes binding only after recorded Customer approval; absent approval by the response deadline, the affected line is cancelled with its financial consequence.
_Avoid_: Admin replacement, automatic size change, equivalent product

**Preorder Fulfillment Readiness**:
The condition where every remaining Order Item in a Preorder has its required accepted production units allocated; initial preorder fulfillment does not split one Order into separate shipments.
_Avoid_: Partial shipment, first-item readiness, batch completion

**Preorder Production Progress**:
The Order-level summary derived from Drop Finalization, relevant Production Batches, and Preorder Allocation: production pending, in production, or ready to ship; Delivery begins only after fulfillment readiness.
_Avoid_: Manually edited order status, Drop status, delivery status

**Customer Notice**:
A reliable, retryable message about a material preorder, payment, production, cancellation, refund, substitution, or fulfillment event; delivery failure does not reverse the underlying business decision.
_Avoid_: Transaction prerequisite, admin note, optional status update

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
