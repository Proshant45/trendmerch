# Database Schema

PostgreSQL schema plan for the TrendMerch ecommerce MVP.

The schema is optimized for:

- ready-stock T-shirts
- preorder drops
- custom requests
- bulk/group requests
- manual bKash/Nagad payments
- COD tracking
- manual courier delivery
- production batches
- admin operations

## 1. Conventions

- Database: PostgreSQL
- Primary keys: `uuid`
- UUID generation: `gen_random_uuid()` from `pgcrypto`
- Money fields: integer BDT, never float
- Status fields: `text` with application constants first
- Timestamps: `created_at`, `updated_at`
- Do not physically delete order/payment/delivery records

Common columns:

```sql
id uuid primary key default gen_random_uuid(),
created_at timestamptz not null default now(),
updated_at timestamptz not null default now()
```

## 2. Core Tables

### `admin_users`

Admin accounts.

```sql
id uuid pk
name text not null
email text not null unique
phone text null
password_hash text not null
role text not null -- owner, operations, designer, social_operator, finance
status text not null default 'active'
last_login_at timestamptz null
created_at timestamptz
updated_at timestamptz
```

Indexes:

- `email` unique
- `role`
- `status`

---

### `categories`

Product categories.

```sql
id uuid pk
name text not null
slug text not null unique
description text null
sort_order int not null default 0
active boolean not null default true
created_at timestamptz
updated_at timestamptz
deleted_at timestamptz null
```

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
created_by_admin_id uuid null references admin_users(id) on delete set null
approved_by_admin_id uuid null references admin_users(id) on delete set null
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
category_id uuid null references categories(id) on delete set null
design_id uuid null references product_designs(id) on delete set null
size_chart_id uuid null references size_charts(id) on delete set null
name text not null
slug text not null unique
description_short text null
description_long text null
product_kind text not null default 'standard' -- standard, custom_template, bulk_template
default_fulfillment_type text not null default 'stock' -- stock, preorder
status text not null default 'draft' -- draft, active, paused, archived
base_price_bdt int not null check (base_price_bdt >= 0)
compare_at_price_bdt int null check (compare_at_price_bdt is null or compare_at_price_bdt >= 0)
fabric_type text null
gsm int null check (gsm is null or gsm > 0)
print_method text null
care_instructions text null
is_featured boolean not null default false
created_at timestamptz
updated_at timestamptz
deleted_at timestamptz null
```

Preorder availability is determined by `drop_products` joined to a live `drops` row, not only by product fields.

Indexes:

- `slug` unique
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
url text not null
alt_text text null
image_type text not null -- mockup, flatlay, lifestyle, artwork, size_chart
sort_order int not null default 0
is_primary boolean not null default false
created_at timestamptz
```

Indexes:

- `product_id`
- `(product_id, sort_order)`

Recommended unique partial index later:

```sql
unique(product_id) where is_primary = true
```

---

### `product_variants`

Purchasable product variants.

```sql
id uuid pk
product_id uuid not null references products(id) on delete restrict
sku text null unique
tshirt_type text not null -- regular, oversized, drop_shoulder
size text not null -- S, M, L, XL, XXL
color_name text not null
color_hex text null
price_override_bdt int null check (price_override_bdt is null or price_override_bdt >= 0)
stock_quantity int not null default 0 check (stock_quantity >= 0)
reserved_quantity int not null default 0 check (reserved_quantity >= 0)
active boolean not null default true
created_at timestamptz
updated_at timestamptz
```

Constraints:

```sql
unique(product_id, tshirt_type, size, color_name)
check (reserved_quantity <= stock_quantity)
```

Available stock:

```text
stock_quantity - reserved_quantity
```

---

## 3. Drops and Preorders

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
advance_amount_bdt int null check (advance_amount_bdt is null or advance_amount_bdt >= 0)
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
drop_price_bdt int null check (drop_price_bdt is null or drop_price_bdt >= 0)
created_at timestamptz
```

Constraints:

```sql
unique(drop_id, product_id)
```

---

## 4. Customers and Orders

### `customers`

Phone-first customer record. Customer login is not required for MVP.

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
source_platform text null -- website, facebook, instagram, tiktok, whatsapp, admin_manual
source_ref text null -- post URL, campaign code, referral note
utm_source text null
utm_medium text null
utm_campaign text null
order_type text not null -- ready_stock, preorder, custom, bulk, manual
subtotal_bdt int not null check (subtotal_bdt >= 0)
delivery_charge_bdt int not null default 0 check (delivery_charge_bdt >= 0)
discount_bdt int not null default 0 check (discount_bdt >= 0)
total_bdt int not null check (total_bdt >= 0)
advance_required_bdt int not null default 0 check (advance_required_bdt >= 0)
amount_due_bdt int not null default 0 check (amount_due_bdt >= 0)
payment_plan text not null -- cod_only, full_prepaid, advance_then_cod, advance_then_manual, manual_full
primary_payment_method text null -- cod, bkash_manual, nagad_manual, bank_transfer
remaining_payment_method text null -- cod, bkash_manual, nagad_manual
payment_status text not null default 'unpaid'
order_status text not null default 'pending_confirmation'
delivery_status text not null default 'not_ready'
notes_customer text null
notes_admin text null
confirmed_at timestamptz null
cancelled_at timestamptz null
completed_at timestamptz null
created_at timestamptz
updated_at timestamptz
```

Order statuses:

```text
pending_confirmation, confirmed, processing, production_pending, in_production, ready_to_ship, shipped, delivered, completed, cancelled, returned, refunded
```

Payment summary statuses:

```text
unpaid, pending_verification, advance_paid, partially_paid, paid, cod_pending, cod_collected, cod_payout_pending, cod_received, rejected, refunded
```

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
unit_price_bdt int not null check (unit_price_bdt >= 0)
quantity int not null check (quantity > 0)
line_total_bdt int not null check (line_total_bdt >= 0)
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

## 5. Payments and Delivery

### `payments`

Manual payment, COD, refund, and future gateway records.

```sql
id uuid pk
order_id uuid not null references orders(id) on delete restrict
method text not null -- cod, bkash_manual, nagad_manual, bank_transfer, gateway
payment_type text not null -- advance, full, cod_collection, remaining, refund
status text not null default 'pending_verification'
amount_bdt int not null check (amount_bdt >= 0)
sender_number_raw text null
sender_number_normalized text null
transaction_id text null
screenshot_url text null
gateway_reference text null
verified_by_admin_id uuid null references admin_users(id) on delete set null
verified_at timestamptz null
rejected_reason text null
notes text null
created_at timestamptz
updated_at timestamptz
```

Payment record statuses:

```text
pending_verification, verified, rejected, cancelled, refunded, cod_pending, cod_collected, cod_received
```

Recommended unique partial index:

```sql
unique(method, transaction_id) where transaction_id is not null
```

---

### `deliveries`

Manual courier shipment tracking.

```sql
id uuid pk
order_id uuid not null unique references orders(id) on delete restrict
zone text not null -- dhaka, outside_dhaka, remote, bulk
courier_partner text null
courier_order_id text null
tracking_id text null
delivery_charge_collected_bdt int not null default 0 check (delivery_charge_collected_bdt >= 0)
courier_cost_bdt int null check (courier_cost_bdt is null or courier_cost_bdt >= 0)
cod_amount_bdt int null check (cod_amount_bdt is null or cod_amount_bdt >= 0)
cod_status text null -- not_applicable, pending_collection, collected_by_courier, payout_pending, payout_received, disputed
cod_collected_at timestamptz null
cod_payout_received_at timestamptz null
courier_fee_bdt int null check (courier_fee_bdt is null or courier_fee_bdt >= 0)
cod_fee_bdt int null check (cod_fee_bdt is null or cod_fee_bdt >= 0)
net_payout_bdt int null check (net_payout_bdt is null or net_payout_bdt >= 0)
status text not null default 'not_ready'
failed_reason text null
redelivery_count int not null default 0 check (redelivery_count >= 0)
pickup_at timestamptz null
shipped_at timestamptz null
delivered_at timestamptz null
returned_at timestamptz null
notes text null
created_at timestamptz
updated_at timestamptz
```

Delivery statuses:

```text
not_ready, ready_to_ship, courier_booked, picked_up, in_transit, out_for_delivery, delivered, delivery_failed, return_initiated, returned_to_sender, lost_or_damaged, cancelled
```

Indexes:

- `order_id` unique
- `tracking_id`
- `courier_partner`
- `status`
- `zone`
- `cod_status`

---

## 6. Request / Quote Workflows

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
budget_bdt int null check (budget_bdt is null or budget_bdt >= 0)
status text not null default 'submitted'
quote_amount_bdt int null check (quote_amount_bdt is null or quote_amount_bdt >= 0)
advance_required_bdt int null check (advance_required_bdt is null or advance_required_bdt >= 0)
proof_url text null
converted_order_id uuid null references orders(id) on delete set null
assigned_admin_id uuid null references admin_users(id) on delete set null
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
budget_bdt int null check (budget_bdt is null or budget_bdt >= 0)
status text not null default 'inquiry_submitted'
quote_amount_bdt int null check (quote_amount_bdt is null or quote_amount_bdt >= 0)
advance_required_bdt int null check (advance_required_bdt is null or advance_required_bdt >= 0)
converted_order_id uuid null references orders(id) on delete set null
assigned_admin_id uuid null references admin_users(id) on delete set null
notes_admin text null
created_at timestamptz
updated_at timestamptz
```

---

## 7. Production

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
total_cost_bdt int null check (total_cost_bdt is null or total_cost_bdt >= 0)
notes text null
created_by_admin_id uuid null references admin_users(id) on delete set null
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
unit_cost_bdt int null check (unit_cost_bdt is null or unit_cost_bdt >= 0)
total_cost_bdt int null check (total_cost_bdt is null or total_cost_bdt >= 0)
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

## 8. Audit and Status History

### `status_history`

Generic status timeline.

```sql
id uuid pk
entity_type text not null -- order, payment, delivery, drop, custom_request, bulk_request, production_batch
entity_id uuid not null
from_status text null
to_status text not null
reason text null
changed_by_admin_id uuid null references admin_users(id) on delete set null
created_at timestamptz
```

---

### `audit_logs`

Sensitive admin action log.

```sql
id uuid pk
admin_user_id uuid null references admin_users(id) on delete set null
action text not null
entity_type text not null
entity_id uuid null
metadata jsonb null
created_at timestamptz
```

---

## 9. P1 / Later Tables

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
assigned_admin_id uuid null references admin_users(id) on delete set null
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
created_by_admin_id uuid null references admin_users(id) on delete set null
created_at timestamptz
updated_at timestamptz
```

---

### `inventory_movements`

Stock audit trail, useful once ready-stock grows.

```sql
id uuid pk
variant_id uuid not null references product_variants(id) on delete restrict
movement_type text not null -- stock_in, stock_reserved, stock_released, stock_sold, returned, adjustment, damaged
quantity_delta int not null
reference_type text null
reference_id uuid null
notes text null
created_by_admin_id uuid null references admin_users(id) on delete set null
created_at timestamptz
```

## 10. Migration Order

Recommended Goose migration sequence:

```text
00001_enable_extensions.sql
00002_admin_users.sql
00003_catalog.sql
00004_drops.sql
00005_customers.sql
00006_orders.sql
00007_payments_deliveries.sql
00008_requests.sql
00009_production.sql
00010_history_audit.sql
00011_social_ops.sql
00012_inventory_movements.sql
```

Important dependency:

- `order_items.production_batch_id` should get its foreign key after `production_batches` exists.

## 11. MVP Build Cut

First migration/build cut should include:

- admin users
- catalog/products/variants
- drops
- customers
- orders/order items
- payments
- deliveries
- custom requests
- bulk requests

Before the first serious preorder fulfillment, add:

- vendors
- production batches
- production batch items
- status history
- audit logs

Social lead and inventory movement tables can come after core commerce works.
