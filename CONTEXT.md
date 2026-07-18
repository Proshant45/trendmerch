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
