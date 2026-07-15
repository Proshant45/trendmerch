# Database Schema

PostgreSQL schema plan for the TrendMerch ecommerce MVP.

> Visual map: [ER diagram](er-diagram.md). Ready-stock lifecycle rules: [ready-stock-lifecycle.md](specs/ready-stock-lifecycle.md). Domain language: [CONTEXT.md](../CONTEXT.md).

The schema is optimized for:

- ready-stock products with generic options and inventory ledgers
- hierarchical catalog categories
- preorder drops
- custom requests
- bulk/group requests
- manual bKash/Nagad payments and COD
- separate order, delivery, and payment lifecycles
- returns and return-to-stock
- production batches (later)
- staff operations with named admin permissions

## 1. Conventions

- Database: PostgreSQL
- Primary keys: `uuid` (application-generated UUIDv7 in lifecycle code; migrations also use `gen_random_uuid()` where convenient)
- **Money fields: integer BDT poisha** (1 taka = 100 poisha). Never float. Customer settlement rounds to nearest whole taka (half-up) with an explicit `rounding_adjustment` on orders.
- Status fields: `text` with application constants first
- Timestamps: `created_at`, `updated_at`
- Do not physically delete order, payment, delivery, return, or inventory movement records
- Stock- and money-affecting commands use idempotency keys and request hashes

Common columns:

```sql
id uuid primary key default gen_random_uuid(),
created_at timestamptz not null default now(),
updated_at timestamptz not null default now()
```

## 2. Core Tables

### `users`

Internal staff users.

```sql
id uuid pk
name text not null
email text not null unique
phone text null
password_hash text not null
role text not null -- admin, manager
status text not null default 'active'
auth_version bigint not null default 1 -- for tracking auth version to invalidate JWTs
last_login_at timestamptz null
created_at timestamptz
updated_at timestamptz
```

Indexes:

- `email` unique
- `role`
- `status`

Allowed roles for MVP: `admin`, `manager`.

---

### `categories`

Hierarchical storefront taxonomy (arbitrary-depth tree). See [ADR 0009](adr/0009-use-hierarchical-categories.md).

```sql
id uuid pk
parent_category_id uuid null references categories(id) on delete restrict
name text not null
slug text not null unique  -- globally unique
description text null
image_object_key text null unique -- R2 object used by the storefront category card
image_url text null
image_alt_text text null
sort_order int not null default 0
status text not null default 'active' -- active, inactive
created_at timestamptz
updated_at timestamptz
deleted_at timestamptz null
```

Rules:

- cycles forbidden (enforced in application)
- products attach to one direct category; parent browsing includes descendants
- an inactive ancestor hides the branch from public navigation without rewriting descendants

Indexes:

- `slug` unique
- `parent_category_id`
- `status`

---

### `hero_slides`

Admin-managed storefront campaign artwork. Only active, non-deleted rows are public.

```sql
id uuid pk
desktop_object_key text null unique
desktop_image_url text null
mobile_object_key text null unique
mobile_image_url text null
alt_text text not null default ''
destination_url text not null -- validated same-site path beginning with /
sort_order int not null default 0
status text not null default 'inactive' -- active, inactive
created_at timestamptz
updated_at timestamptz
deleted_at timestamptz null
```

Activation requires desktop artwork, non-empty alt text, and a safe internal destination. Mobile artwork is optional.

---

### `size_charts`

Reusable size charts for regular/oversized/drop-shoulder products.

```sql
id uuid pk
name text not null
tshirt_type text not null -- regular, oversized, drop_shoulder
chart_data jsonb not null
unit text not null default 'inch'
notes text null
active boolean not null default true
created_at timestamptz
updated_at timestamptz
```

---

### `product_designs`

Design/artwork concept separate from sellable products.

```sql
id uuid pk
title text not null
slug text null unique
design_type text not null -- meme, event, typography, campus, custom, bulk, evergreen
source_trend text null
brief text null
risk_level text not null default 'low' -- low, medium, high, rejected
risk_notes text null
artwork_url text null
mockup_url text null
status text not null default 'idea' -- idea, review, approved, rejected, archived
created_by_user_id uuid null references users(id) on delete set null
approved_by_user_id uuid null references users(id) on delete set null
approved_at timestamptz null
created_at timestamptz
updated_at timestamptz
```

Indexes:

- `design_type`
- `status`
- `risk_level`

---

### `products`

Public sellable products.

```sql
id uuid pk
category_id uuid not null references categories(id)
design_id uuid null references product_designs(id) on delete set null
size_chart_id uuid null references size_charts(id) on delete set null
name text not null
slug text not null unique
product_code text null unique  -- immutable short SKU prefix once set
short_description text null
long_description text null
product_kind text not null default 'standard' -- standard, custom_template, bulk_template
default_fulfillment_type text not null default 'stock' -- stock, preorder
status text not null default 'draft' -- draft, active, paused, archived
base_price int not null check (base_price >= 0)  -- poisha
fabric text null
gsm int null check (gsm is null or gsm > 0)
fit text null
print_method text null
care_instructions text null
country_of_origin text null
is_featured boolean not null default false
created_at timestamptz
updated_at timestamptz
deleted_at timestamptz null
```

Storefront sale prices are scheduled separately rather than stored as mutable product prices:

```sql
product_sales (
  id uuid primary key,
  product_id uuid not null references products(id),
  variant_id uuid null references product_variants(id),
  sale_price int not null,
  label text not null,
  starts_at timestamptz not null,
  ends_at timestamptz not null,
  active boolean not null
)
```

Variant-targeted sales take precedence over product-wide sales. Active sales for the same target may not overlap. Coupons apply after sale pricing.

Ordered storefront detail blocks are stored in `product_content_sections` with `section_type`, `title`, `body`, and `sort_order`.
Catalog administrators manage these blocks through dedicated create, list, update, reorder, and delete endpoints. Public responses expose only `id`, `section_type`, `title`, `body`, and `sort_order`; persistence ownership and timestamps remain internal.

Activation (status → `active`) requires an effectively active category, at least one active variant, a primary image, and valid resolved prices. Zero stock is allowed. Archive is terminal. All catalog deletion is logical.

Preorder availability is determined by `drop_products` joined to a live `drops` row, not only by product fields.

Indexes:

- `slug` unique
- `product_code` unique (partial where not null)
- `category_id`
- `design_id`
- `product_kind`
- `default_fulfillment_type`
- `status`
- `is_featured`

---

### `product_images`

Product image/mockup gallery.

```sql
id uuid pk
product_id uuid not null references products(id) on delete cascade
object_key text not null unique
url text not null
alt_text text null
image_type text not null -- mockup, flatlay, lifestyle, artwork
sort_order int not null default 0
is_primary boolean not null default false
created_at timestamptz
updated_at timestamptz
```

Indexes:

- `product_id`
- `(product_id, sort_order)`

Recommended unique partial index:

```sql
unique(product_id) where is_primary = true
```

The backend must also unset other primary images for the product when a new primary image is created or selected.

---

### `product_options`

Ordered configurable axes owned by a product (e.g. Size, Color). See [ADR 0010](adr/0010-generate-variants-from-product-owned-options.md).

```sql
id uuid pk
product_id uuid not null references products(id) on delete restrict
name text not null
presentation_type text not null default 'text'  -- text, color, image
sort_order int not null default 0
active boolean not null default true
created_at timestamptz
updated_at timestamptz
unique(product_id, name)
```

### `product_option_values`

Ordered allowed values within an option.

```sql
id uuid pk
product_option_id uuid not null references product_options(id) on delete restrict
label text not null
swatch_hex text null
image_url text null
sort_order int not null default 0
active boolean not null default true
created_at timestamptz
updated_at timestamptz
unique(product_option_id, label)
```

### `variant_option_values`

Join table: which option values compose a variant.

```sql
variant_id uuid not null references product_variants(id) on delete restrict
option_value_id uuid not null references product_option_values(id) on delete restrict
primary key (variant_id, option_value_id)
```

### `product_variants`

Purchasable combinations of a product’s option values. Inventory identity is the variant SKU; stock quantities live in inventory tables, not as the primary counters here.

```sql
id uuid pk
product_id uuid not null references products(id) on delete restrict
sku text null unique                    -- immutable once assigned
combination_key text null               -- stable identity within product; 'default' for no-option products
-- Legacy presentation columns (migration compatibility; not identity for new generic variants):
tshirt_type text not null default ''
size text not null default ''
color_name text not null default ''
color_hex text null
price_override int null check (price_override is null or price_override >= 0)  -- poisha
stock_quantity int not null default 0   -- legacy; not source of truth for ready-stock
reserved_quantity int not null default 0 -- legacy; not source of truth for ready-stock
active boolean not null default true
created_at timestamptz
updated_at timestamptz
```

Constraints / indexes:

```sql
unique index on sku where sku is not null
unique index on (product_id, combination_key) where combination_key is not null
```

A product without options has one default variant. Option configuration reconciles the Cartesian matrix (cap 100). Merchandising (price override, active) is updated without rewriting SKU or combination identity.

Resolved price:

```text
coalesce(price_override, product.base_price)
```

Available stock (ready-stock):

```text
max(0, inventory_balances.on_hand_quantity - inventory_balances.reserved_quantity)
```

---

## 3. Inventory (ready-stock)

See [ADR 0007](adr/0007-inventory-ledgers-with-cached-variant-totals.md).

### `inventory_locations`

```sql
id uuid pk
code text not null unique
name text not null
active boolean not null default true
created_at timestamptz
updated_at timestamptz
```

Seeded default: id `00000000-0000-0000-0000-000000000001`, code `main`.

### `inventory_balances`

Cached projection per variant and location. Updated in the same transaction as movements and reservations.

```sql
variant_id uuid not null references product_variants(id) on delete restrict
location_id uuid not null references inventory_locations(id) on delete restrict
on_hand_quantity int not null default 0 check (on_hand_quantity >= 0)
reserved_quantity int not null default 0 check (reserved_quantity >= 0)
updated_at timestamptz not null default now()
primary key (variant_id, location_id)
```

### `inventory_movements`

Immutable on-hand ledger.

```sql
id uuid pk
variant_id uuid not null references product_variants(id) on delete restrict
location_id uuid not null references inventory_locations(id) on delete restrict
quantity_delta int not null check (quantity_delta <> 0)
resulting_on_hand_quantity int not null check (resulting_on_hand_quantity >= 0)
reason text not null
  -- initial_stock, restock, correction_increase, correction_decrease,
  -- dispatch, return_to_stock, damage, loss
note text null
source_type text null
source_id uuid null
actor_type text not null  -- customer, admin, system, courier
actor_id uuid null
idempotency_key text not null unique
created_at timestamptz
```

### `stock_reservations`

One reservation per order item while confirmed and undispatched.

```sql
id uuid pk
order_item_id uuid not null unique references order_items(id) on delete restrict
variant_id uuid not null references product_variants(id) on delete restrict
location_id uuid not null references inventory_locations(id) on delete restrict
quantity int not null check (quantity > 0)
state text not null  -- active, released, consumed
idempotency_key text not null unique
created_at timestamptz
released_at timestamptz null
consumed_at timestamptz null
```

---

## 4. Drops and Preorders

### `drops`

Preorder/drop campaigns.

```sql
id uuid pk
code text not null unique -- DROP-001
name text not null
slug text not null unique
theme text null
description text null
status text not null default 'draft'
starts_at timestamptz null
closes_at timestamptz null
estimated_production_start date null
estimated_delivery_start date null
estimated_delivery_end date null
payment_rule text not null default 'advance_required' -- full_payment, advance_required, cod_remaining_allowed
advance_amount int null check (advance_amount is null or advance_amount >= 0)
minimum_order_threshold int null check (minimum_order_threshold is null or minimum_order_threshold > 0)
social_post_url text null
created_at timestamptz
updated_at timestamptz
```

Constraints:

```sql
check (closes_at is null or starts_at is null or closes_at > starts_at)
check (estimated_delivery_end is null or estimated_delivery_start is null or estimated_delivery_end >= estimated_delivery_start)
```

Status values:

```text
draft, scheduled, live, closing_soon, closed, production_pending, in_production, fulfilled, archived, cancelled
```

---

### `drop_products`

Products included in a drop.

```sql
id uuid pk
drop_id uuid not null references drops(id) on delete cascade
product_id uuid not null references products(id) on delete restrict
sort_order int not null default 0
featured boolean not null default false
drop_price int null check (drop_price is null or drop_price >= 0)
created_at timestamptz
```

Constraints:

```sql
unique(drop_id, product_id)
```

---

## 5. Customers and Orders

### `customers`

Phone-first customer record. Customer checkout requires OTP-authenticated customer JWT ([ADR 0005](adr/0005-authenticated-only-customer-checkout.md)).

```sql
id uuid pk
name text null
phone_raw text not null
phone_normalized text not null unique
email text null
default_district text null
default_area text null
default_address text null
failed_delivery_count int not null default 0 check (failed_delivery_count >= 0)
successful_order_count int not null default 0 check (successful_order_count >= 0)
notes text null
created_at timestamptz
updated_at timestamptz
```

Phone normalization target:

```text
+8801XXXXXXXXX
```

---

### `customer_otps`

One-time passwords for customer authentication.

```sql
id uuid pk
phone_normalized text not null
otp_code text not null
expires_at timestamptz not null
attempts int not null default 0
verified boolean not null default false
created_at timestamptz
```

Indexes:
- `phone_normalized`
- `expires_at`

---

### `orders`

Main order record.

```sql
id uuid pk
order_number text not null unique
customer_id uuid null references customers(id) on delete set null
customer_name text not null
customer_phone_raw text not null
customer_phone_normalized text not null
customer_email text null
delivery_address text not null
district text null
area text null
delivery_zone text not null default 'inside_dhaka' -- inside_dhaka, outside_dhaka
source_platform text null -- website, facebook, instagram, tiktok, whatsapp, admin_manual
source_ref text null -- post URL, campaign code, referral note
utm_source text null
utm_medium text null
utm_campaign text null
order_type text not null -- ready_stock, preorder, custom, bulk, manual
subtotal int not null check (subtotal >= 0)                    -- poisha
delivery_charge int not null default 0 check (delivery_charge >= 0)
discount int not null default 0 check (discount >= 0)
rounding_adjustment int not null default 0  -- nearest-taka half-up delta applied to total
total int not null check (total >= 0)                          -- settlement total after rounding
advance_required int not null default 0 check (advance_required >= 0)
amount_due int not null default 0 check (amount_due >= 0)
payment_plan text not null -- cod_only, full_prepaid, advance_then_cod, advance_then_manual, manual_full
primary_payment_method text null -- cod, bkash_manual, nagad_manual, bank_transfer
remaining_payment_method text null -- cod, bkash_manual, nagad_manual
payment_status text not null default 'unpaid'   -- cached projection from payments ledger
order_status text not null default 'pending_confirmation'
delivery_status text not null default 'not_ready'  -- denormalized; see deliveries table
notes_customer text null
notes_admin text null
confirmed_at timestamptz null
cancelled_at timestamptz null
completed_at timestamptz null
created_at timestamptz
updated_at timestamptz
```

Order commercial statuses (ready-stock commands own transitions for ready-stock):

```text
pending_confirmation, confirmed, processing, production_pending, in_production,
ready_to_ship, shipped, delivered, completed, cancelled, returned, partially_returned, refunded
```

Ready-stock lifecycle note: dispatch/deliver progress primarily in `deliveries`; order may auto-complete when delivery is `delivered` and payment is settled. See [ADR 0006](adr/0006-separate-order-delivery-and-payment-lifecycles.md).

Payment summary statuses (projection):

```text
unpaid, pending_verification, advance_paid, partially_paid, paid,
cod_pending, cod_collected, cod_payout_pending, cod_received,
rejected, refunded, partially_refunded
```

Default delivery charges (poisha): `inside_dhaka` = 8000 (৳80), `outside_dhaka` = 13000 (৳130).

Indexes:

- `order_number` unique
- `customer_id`
- `customer_phone_normalized`
- `order_type`
- `source_platform`
- `payment_status`
- `order_status`
- `delivery_status`
- `created_at`

---

### `order_number_counters`

Monotonically increasing daily counter for generating sequential custom `order_number` prefixes.

```sql
order_date date pk
last_value bigint not null check (last_value > 0)
```

---

### `order_items`

Line items with historical snapshots.

```sql
id uuid pk
order_id uuid not null references orders(id) on delete restrict
product_id uuid null references products(id) on delete set null
variant_id uuid null references product_variants(id) on delete set null
drop_id uuid null references drops(id) on delete set null
product_name_snapshot text not null
variant_label_snapshot text null
tshirt_type_snapshot text null
size_snapshot text null
color_snapshot text null
unit_price int not null check (unit_price >= 0)
quantity int not null check (quantity > 0)
line_total int not null check (line_total >= 0)
fulfillment_type text not null -- stock, preorder, custom, bulk
production_batch_id uuid null -- FK added after production_batches exists
created_at timestamptz
```

Indexes:

- `order_id`
- `product_id`
- `variant_id`
- `drop_id`
- `fulfillment_type`
- `production_batch_id`

---

## 5b. Reviews

### `product_reviews`

Public customer reviews for specific products.

```sql
id uuid pk
product_id uuid not null references products(id) on delete cascade
customer_id uuid not null references customers(id) on delete cascade
customer_name text not null
location text null
rating int not null check (rating >= 1 and rating <= 5)
comment text not null
status text not null default 'pending' -- pending, approved, rejected
created_at timestamptz
updated_at timestamptz
```

Indexes:
- `product_id`
- `customer_id`
- `status`
- `created_at`

---

### `service_reviews`

Public customer reviews for overall service.

```sql
id uuid pk
customer_id uuid not null unique references customers(id) on delete cascade
customer_name text not null
location text null
rating int not null check (rating >= 1 and rating <= 5)
comment text not null
status text not null default 'pending' -- pending, approved, rejected
created_at timestamptz
updated_at timestamptz
```

Indexes:
- `customer_id`
- `status`
- `created_at`

---

## 6. Payments, Delivery, and Returns

Verified payment rows are the financial source of truth; order totals/status are cached projections.

### `payments`

```sql
id uuid pk
order_id uuid not null references orders(id) on delete restrict
parent_payment_id uuid null references payments(id) on delete restrict  -- refunds link to a payment
kind text not null  -- payment, refund
amount int not null check (amount > 0)  -- poisha
currency text not null default 'BDT'
method text not null  -- cod, bkash_manual, nagad_manual, bank_transfer, manual, ...
status text not null  -- submitted, verified, rejected, completed, failed
external_reference text null  -- e.g. bKash trx id, courier payout ref
reason text null  -- required for refunds / corrections
actor_type text not null  -- customer, admin, system, courier
actor_id uuid null
idempotency_key text not null unique
request_hash text not null default ''
created_at timestamptz
updated_at timestamptz
```

Notes:

- refunds cannot exceed verified receipts; they may require cancellation, accepted return quantities, or an explained correction
- delivery charges are non-refundable after dispatch unless an admin refund includes them with policy override
- schema still allows `submitted` for a future customer-submit → admin-verify path; current admin record-payment command writes `verified` directly

### `business_profiles`

Singleton issuer identity required before financial documents can be issued. Currency and timezone are fixed to `BDT` and `Asia/Dhaka`; tax-invoice mode is currently disabled.

### `financial_documents`

Immutable commercial snapshots for `invoice`, `receipt`, `credit_note`, and `refund_receipt`. Each row has an independent human-readable number, lifecycle status, JSON snapshot, content hash, template version, and idempotency key. There is one Invoice per Order and one Receipt or Refund Receipt per Payment.

### `financial_document_counters`

Concurrency-safe yearly counters by document type for `TM-INV`, `TM-RCP`, `TM-CRN`, and `TM-RFR` numbering.

### `financial_document_events`

Append-only audit trail for issuance, payment application, voiding, crediting, and reversal. Delivery-ready issuance/status events are also written to `outbox_events` in the same transaction.

---

### `deliveries`

Provider-neutral delivery record (1:1 with order for ready-stock). Courier-specific booking states deferred.

```sql
id uuid pk
order_id uuid not null unique references orders(id) on delete restrict
status text not null  -- ready, dispatched, delivered, returned
courier_provider text null
courier_reference text null
dispatched_at timestamptz null
delivered_at timestamptz null
returned_at timestamptz null
created_at timestamptz
updated_at timestamptz
```

Created at order confirmation (`status = ready`). Dispatch and deliver commands advance status. Extended courier COD fee fields from earlier plans are deferred.

---

### `returns` / `return_items`

Post-dispatch goods handling. Exchanges link a return to a replacement order.

```sql
-- returns
id uuid pk
order_id uuid not null references orders(id) on delete restrict
status text not null  -- requested, received, inspected, rejected
actor_type text not null
actor_id uuid null
reason text null
replacement_order_id uuid null unique references orders(id) on delete restrict
idempotency_key text not null unique
request_hash text not null default ''
created_at timestamptz
updated_at timestamptz

-- return_items
id uuid pk
return_id uuid not null references returns(id) on delete restrict
order_item_id uuid not null references order_items(id) on delete restrict
quantity int not null check (quantity > 0)
disposition text null  -- sellable, damaged, rejected (set on inspect)
refund_amount int not null default 0 check (refund_amount >= 0)
unique(return_id, order_item_id)
```

Only `sellable` accepted units create `return_to_stock` inventory movements.

---

Courier booking, COD fee, and multi-hop tracking fields remain product backlog. Provider-neutral statuses above are the ready-stock source of truth.

---

## 6b. Lifecycle operations tables

### `idempotency_records`

```sql
key text primary key
operation text not null
request_hash text not null
resource_type text null
resource_id uuid null
response_status int null
response_body jsonb null
created_at timestamptz
```

### `lifecycle_transitions`

Audit trail of explicit lifecycle commands.

```sql
id uuid pk
aggregate_type text not null
aggregate_id uuid not null
from_state text null
to_state text not null
reason text null
actor_type text not null
actor_id uuid null
idempotency_key text null
request_hash text not null default ''
created_at timestamptz
```

Unique partial index on `idempotency_key` where not null.

### `outbox_events`

Transactional outbox for lifecycle facts. See [ADR 0008](adr/0008-use-a-transactional-outbox-for-lifecycle-events.md).

```sql
id uuid pk
event_type text not null
aggregate_type text not null
aggregate_id uuid not null
payload jsonb not null
occurred_at timestamptz not null default now()
processed_at timestamptz null
```

### `admin_permissions`

Named capabilities on staff users.

```sql
user_id uuid not null references users(id) on delete cascade
permission text not null
  -- catalog.manage, inventory.adjust, orders.manage, payments.manage
created_at timestamptz
primary key (user_id, permission)
```

Role seed defaults: `admin` gets all four; `manager` gets `catalog.manage` and `orders.manage`.

---

## 7. Request / Quote Workflows

### `custom_requests`

Custom single-order requests before conversion to order.

```sql
id uuid pk
request_number text not null unique
customer_id uuid null references customers(id) on delete set null
customer_name text not null
phone_raw text not null
phone_normalized text not null
email text null
tshirt_type text null
size text null
color text null
quantity int not null default 1 check (quantity > 0)
design_text text null
reference_file_url text null
description text null
deadline date null
delivery_location text null
budget int null check (budget is null or budget >= 0)
status text not null default 'submitted'
quote_amount int null check (quote_amount is null or quote_amount >= 0)
advance_required int null check (advance_required is null or advance_required >= 0)
proof_url text null
converted_order_id uuid null references orders(id) on delete set null
assigned_user_id uuid null references users(id) on delete set null
notes_admin text null
created_at timestamptz
updated_at timestamptz
```

---

### `bulk_requests`

Bulk/group/event quote requests.

```sql
id uuid pk
request_number text not null unique
contact_name text not null
organization_name text null
phone_raw text not null
phone_normalized text not null
email text null
quantity int not null check (quantity > 0)
tshirt_type text null
size_breakdown jsonb null
design_reference_url text null
description text null
deadline date null
delivery_location text null
budget int null check (budget is null or budget >= 0)
status text not null default 'inquiry_submitted'
quote_amount int null check (quote_amount is null or quote_amount >= 0)
advance_required int null check (advance_required is null or advance_required >= 0)
converted_order_id uuid null references orders(id) on delete set null
assigned_user_id uuid null references users(id) on delete set null
notes_admin text null
created_at timestamptz
updated_at timestamptz
```

---

## 8. Production

Production tables are needed before fulfilling the first serious preorder drop.

### `vendors`

```sql
id uuid pk
name text not null
contact_person text null
phone text null
address text null
capabilities jsonb null
rating int null check (rating is null or rating between 1 and 5)
status text not null default 'active' -- active, backup, paused, rejected
notes text null
created_at timestamptz
updated_at timestamptz
```

---

### `production_batches`

```sql
id uuid pk
batch_number text not null unique
drop_id uuid null references drops(id) on delete set null
vendor_id uuid null references vendors(id) on delete set null
source_type text not null -- drop, custom, bulk, restock
status text not null default 'draft'
expected_completion_date date null
actual_completion_date date null
total_quantity int not null default 0 check (total_quantity >= 0)
total_cost int null check (total_cost is null or total_cost >= 0)
notes text null
created_by_user_id uuid null references users(id) on delete set null
created_at timestamptz
updated_at timestamptz
```

Production batch statuses:

```text
draft, artwork_ready, quantity_locked, vendor_quote_pending, vendor_confirmed, sent_to_vendor, in_production, received_from_vendor, qc_in_progress, qc_passed, qc_failed, ready_for_dispatch, completed, cancelled
```

---

### `production_batch_items`

```sql
id uuid pk
production_batch_id uuid not null references production_batches(id) on delete cascade
product_id uuid null references products(id) on delete set null
variant_id uuid null references product_variants(id) on delete set null
product_name_snapshot text not null
tshirt_type_snapshot text null
size_snapshot text null
color_snapshot text null
quantity int not null check (quantity > 0)
unit_cost int null check (unit_cost is null or unit_cost >= 0)
total_cost int null check (total_cost is null or total_cost >= 0)
qc_passed_quantity int null check (qc_passed_quantity is null or qc_passed_quantity >= 0)
qc_failed_quantity int null check (qc_failed_quantity is null or qc_failed_quantity >= 0)
notes text null
created_at timestamptz
```

After this table exists, add FK:

```sql
alter table order_items
  add constraint order_items_production_batch_id_fkey
  foreign key (production_batch_id) references production_batches(id) on delete set null;
```

---

## 9. Audit and Status History

### `status_history`

Generic status timeline.

```sql
id uuid pk
entity_type text not null -- order, payment, delivery, drop, custom_request, bulk_request, production_batch
entity_id uuid not null
from_status text null
to_status text not null
reason text null
changed_by_user_id uuid null references users(id) on delete set null
created_at timestamptz
```

---

### `audit_logs`

Sensitive admin action log.

```sql
id uuid pk
user_id uuid null references users(id) on delete set null
action text not null
entity_type text not null
entity_id uuid null
metadata jsonb null
created_at timestamptz
```

---

## 10. P1 / Later Tables

### `social_leads`

Manual social lead capture.

```sql
id uuid pk
platform text not null -- facebook, instagram, tiktok, whatsapp, messenger
post_url text null
customer_profile_url text null
customer_name text null
phone_raw text null
phone_normalized text null
message_text text not null
intent text not null
product_id uuid null references products(id) on delete set null
drop_id uuid null references drops(id) on delete set null
status text not null default 'new'
converted_order_id uuid null references orders(id) on delete set null
converted_custom_request_id uuid null references custom_requests(id) on delete set null
converted_bulk_request_id uuid null references bulk_requests(id) on delete set null
assigned_user_id uuid null references users(id) on delete set null
notes text null
created_at timestamptz
updated_at timestamptz
```

---

### `reply_templates`

Reusable support/social replies.

```sql
id uuid pk
title text not null
category text not null -- price, delivery, cod, preorder, custom, bulk, exchange
body text not null
language_style text not null -- bangla, english, banglish
active boolean not null default true
created_by_user_id uuid null references users(id) on delete set null
created_at timestamptz
updated_at timestamptz
```

---

## 11. MVP Build Cut

**Implemented foundation (migrations through ready-stock lifecycle):**

- users + `admin_permissions`
- hierarchical categories, products (`product_code`), product images (unique primary)
- product options / option values / variant option values
- product variants with SKU + `combination_key` (legacy size/color/type columns retained)
- inventory locations, balances, movements, stock reservations
- drops + drop products
- customers (OTP auth, `customer_otps`)
- orders / order items (+ `rounding_adjustment`, `delivery_zone`, `order_number_counters`)
- product and service reviews (`product_reviews`, `service_reviews`)
- payments ledger, deliveries (provider-neutral), returns / return_items
- idempotency_records, lifecycle_transitions, outbox_events

**Still later:**

- vendors, production batches / items
- custom/bulk request tables as first-class DB (if not already migrated)
- rich courier COD fee tracking on deliveries
- social leads, reply templates
- outbox worker that sets `processed_at`
- drop legacy `product_variants.stock_quantity` / `reserved_quantity` once no readers remain
