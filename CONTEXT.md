# TrendMerch Web Context

Frontend for TrendMerch, a Bangladesh-focused platform that turns fast-moving culture into customizable merchandise.

## Language

**Drop**:
A limited-time preorder campaign where customers order merchandise that is subsequently produced and fulfilled as one run.
_Avoid_: Campaign, launch

Drop lifecycle statuses are canonical backend facts. “Closing soon” is derived from the live Drop’s close time, and production completion is distinct from order delivery.

**Concept**:
A trend, cultural moment, creative brief, or approved artwork that can be applied to one or more merchandise products.
_Avoid_: Product, SKU

**Merchandise type**:
The physical product family being sold, such as a T-shirt, hoodie, cap, tote bag, mug, or poster.
_Avoid_: Design, trend

**Product**:
A public sellable application of a concept to a merchandise type. One concept may produce several products.
_Avoid_: Artwork, trend

**Product option**:
A product-owned configurable axis such as size, color, material, finish, capacity, or closure.
_Avoid_: Hardcoded universal size/color fields

**Product specification**:
An ordered descriptive label and plain-text display value owned by one Product, such as material, weight, capacity, finish, or country of origin; labels are unique within that Product and it does not create a purchasable variation.
_Avoid_: Product option, content section, shared specification definition

**Preorder**:
An order placed for a product belonging to an active drop before production begins.
_Avoid_: Booking, reserve order

**Ready-stock**:
A fulfilment mode for a variant that is currently in inventory and available for dispatch after confirmation.
_Avoid_: In-stock, available stock

**Order**:
A customer's request to purchase ready-stock or preorder products.
_Avoid_: Transaction, checkout-record

**Customization**:
Customer-supplied content or production choices beyond standard product options, such as a name, logo, image, text, or placement request.
_Avoid_: Using custom for ordinary variant selection

**Storefront Announcement**:
An ordered, optionally scheduled message shown in the storefront announcement bar, with an optional customer-facing destination.
_Avoid_: Site setting, banner text

**Email Subscription**:
A person's explicit consent to receive TrendMerch marketing and drop-announcement email at one address, retained until they unsubscribe.
_Avoid_: Newsletter response, customer notification, SMS subscription

**Business Social Link**:
An ordered public social or messaging destination owned by the Business Profile and identified by its platform.
_Avoid_: Hardcoded social URL, campaign link, source attribution

**Business Profile**:
The singleton identity and official contact record for TrendMerch used by commerce documents and public storefront surfaces.
_Avoid_: Footer settings, issuer settings, contact-page configuration

**Business Address**:
The official address published for the business and used on commerce documents; it does not promise customer visits or order pickup.
_Avoid_: Pickup location, delivery address, store location

**Trade Licence Number**:
The optional government-issued trade licence identifier held by the business, distinct from any tax identifier.
_Avoid_: Tax identifier, TIN, BIN

**Support Request**:
An inbound request for staff help with a general, account, order, payment, delivery, or return matter, optionally associated with a Customer or Order.
_Avoid_: Social lead, custom request, bulk request

**Support Contact Event**:
A timestamped record of a manual support contact attempt or completed interaction through a stated channel.
_Avoid_: Automated reply, internal note, notification delivery

**Admin Dashboard**:
The staff-facing overview that gives operational workload and business performance equal prominence, helping staff see both what needs action and how the business is performing.
_Avoid_: Work queue, analytics report

**Confirmed Order Value**:
The total commercial value of accepted Orders, excluding Orders that are pending acceptance or cancelled. It is attributed to the Order's confirmation time using Asia/Dhaka calendar boundaries.
_Avoid_: Revenue, cash received, gross sales

**Net Settled Receipts**:
Money settled to TrendMerch through verified non-COD payments and received courier payouts, minus completed refunds; COD collection before courier payout is excluded. It is attributed to the settlement ledger event's time using Asia/Dhaka calendar boundaries.
_Avoid_: Revenue, order value, customer collections

**Operational Queue**:
A live group of records that require or may soon require staff action, organized across orders and payments, fulfilment and delivery, drops and production, inventory and catalog, or customers and support. Healthy zero-count work is collapsed so active risk remains prominent.
_Avoid_: Analytics metric, navigation list, report
