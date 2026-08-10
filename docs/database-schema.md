# Database Schema

Implemented PostgreSQL schema represented by the active files in `db/migrations/`. This document describes the current database, not proposed or future entities. The migrations remain authoritative.

> Visual map: [ER diagram](er-diagram.md). Money columns are integer BDT poisha unless stated otherwise.

Composite unique keys are listed as complete definitions under Constraints; `UK` appears beside a column only for single-column uniqueness.

### `storefront_collections`

```text
id uuid [PK] NOT NULL
name text NOT NULL
slug text [UK] NOT NULL
description text NOT NULL DEFAULT ''
status text NOT NULL DEFAULT 'draft'
starts_at timestamp with time zone NULL
ends_at timestamp with time zone NULL
published_at timestamp with time zone NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
```

Constraints enforce non-empty names/slugs, `draft | active | archived` status, unique slugs, and an end time after the start time when both are present.

### `storefront_collection_products`

```text
collection_id uuid [PK, FK → storefront_collections.id] NOT NULL
product_id uuid [PK, FK → products.id] NOT NULL
sort_order integer NOT NULL DEFAULT 0
created_at timestamp with time zone NOT NULL DEFAULT now()
```

Membership is unique per Collection and Product. Collection deletion cascades membership; Product deletion is restricted. Sort order must be non-negative.

### `homepage_sections`

```text
id uuid [PK] NOT NULL
kind text NOT NULL
collection_id uuid [UK, FK → storefront_collections.id] NULL
title text NOT NULL
description text NOT NULL DEFAULT ''
action_label text NOT NULL DEFAULT ''
enabled boolean NOT NULL DEFAULT true
sort_order integer NOT NULL DEFAULT 0
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
```

Built-in kinds are unique and include categories, new arrivals, on sale, trending now, active drop, and fresh formats. Curated sections require exactly one Collection; non-curated sections cannot reference one. Sort order must be non-negative.

## Tables

### `manual_payment_methods`

```text
method text [PK] NOT NULL
enabled boolean NOT NULL DEFAULT false
display_label text NOT NULL
destination text NOT NULL DEFAULT ''
instructions text NOT NULL DEFAULT ''
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
```

Constraints:

- `manual_payment_methods_method_check`: CHECK method is `bkash_manual` or `nagad_manual`
- `manual_payment_methods_label_check`: CHECK display label is non-empty
- `manual_payment_methods_enabled_destination_check`: CHECK enabled methods have a non-empty destination

Public checkout responses expose only enabled methods and display-safe fields. Future gateway credentials must remain in a separate private configuration model.

---

### `admin_permissions`

```text
user_id uuid [PK, FK → users.id] NOT NULL
permission text [PK] NOT NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
```

Constraints:

- `admin_permissions_user_id_fkey`: FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
- `admin_permissions_permission_check`: allowed values additionally include `subscribers.manage` and `support.manage` alongside the existing catalog, inventory, order, payment, promotion, drop, and refund permissions.

---

### `business_profiles`

```text
id uuid [PK] NOT NULL
trading_name text NOT NULL
legal_name text NULL
address text NOT NULL
phone text NOT NULL
email text NULL
logo_url text NULL
currency text NOT NULL DEFAULT 'BDT'::text
timezone text NOT NULL DEFAULT 'Asia/Dhaka'::text
tax_identifier text NULL
trade_license_number text NULL
tax_invoice_enabled boolean NOT NULL DEFAULT false
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
```

### `storefront_announcements`

Ordered global announcement-bar records with `message`, optional paired `action_label`/`action_url`, `enabled`, optional `starts_at`/`ends_at`, `sort_order`, and timestamps. Constraints enforce message/action lengths, complete actions, valid schedules, and non-negative ordering.

### `business_social_links`

Business Profile-owned public destinations with unique supported `platform` per profile, HTTPS `url`, `enabled`, `sort_order`, and timestamps. Deleting the Business Profile cascades its links.

### `email_subscriptions`

Case-normalized unique `email`, current `active | unsubscribed` status, opaque unsubscribe-token hash, source, consent/unsubscribe timestamps, and record timestamps.

### `email_subscription_events`

Append-only `subscribed | unsubscribed | reactivated` consent history belonging to an Email Subscription, including source, `public | admin | system` actor type, optional Admin User, and occurrence time.

### `support_request_counters`

Yearly counter used to allocate human-readable `TM-SUP-{year}-{sequence}` references transactionally.

### `support_requests`

Support identity/contact snapshot, optional Customer and verified Order links, claimed order number, controlled category, message, lifecycle status, staff priority/assignment, rejection disposition, next follow-up, and lifecycle timestamps. Indexes support the operational queue and Customer history.

### `support_request_entries`

Append-only internal notes and manual Support Contact Events belonging to one Support Request, with staff author, optional contact channel/outcome, and timestamp.

### `admin_audit_events`

Append-only staff audit facts with action, resource type/identifier, JSON metadata, and occurrence time. Subscriber export audit metadata records filters and row count without copying exported email addresses.

Constraints:

- `business_profiles_address_check`: CHECK ((length(btrim(address)) > 0))
- `business_profiles_currency_check`: CHECK ((currency = 'BDT'::text))
- `business_profiles_phone_check`: CHECK ((length(btrim(phone)) > 0))
- `business_profiles_timezone_check`: CHECK ((timezone = 'Asia/Dhaka'::text))
- `business_profiles_trading_name_check`: CHECK ((length(btrim(trading_name)) > 0))

Indexes:

- `business_profiles_singleton`: CREATE UNIQUE INDEX business_profiles_singleton ON public.business_profiles USING btree ((true))

---

### `categories`

```text
id uuid [PK] NOT NULL
name text NOT NULL
slug text [UK] NOT NULL
description text NULL
sort_order integer NOT NULL DEFAULT 0
status text NOT NULL DEFAULT 'active'::text
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
deleted_at timestamp with time zone NULL
parent_category_id uuid [FK → categories.id] NULL
image_object_key text NULL
image_url text NULL
image_alt_text text NULL
```

Constraints:

- `categories_slug_key`: UNIQUE (slug)
- `categories_parent_category_id_fkey`: FOREIGN KEY (parent_category_id) REFERENCES categories(id) ON DELETE RESTRICT

Indexes:

- `idx_categories_deleted_at`: CREATE INDEX idx_categories_deleted_at ON public.categories USING btree (deleted_at)
- `idx_categories_image_object_key`: CREATE UNIQUE INDEX idx_categories_image_object_key ON public.categories USING btree (image_object_key) WHERE ((image_object_key IS NOT NULL) AND (image_object_key <> ''::text))
- `idx_categories_parent`: CREATE INDEX idx_categories_parent ON public.categories USING btree (parent_category_id)
- `idx_categories_slug`: CREATE INDEX idx_categories_slug ON public.categories USING btree (slug)
- `idx_categories_status`: CREATE INDEX idx_categories_status ON public.categories USING btree (status)

---

### `coupon_drop_scopes`

```text
coupon_id uuid [PK, FK → coupons.id] NOT NULL
drop_id uuid [PK, FK → drops.id] NOT NULL
```

Constraints:

- `coupon_drop_scopes_coupon_id_fkey`: FOREIGN KEY (coupon_id) REFERENCES coupons(id) ON DELETE CASCADE
- `coupon_drop_scopes_drop_id_fkey`: FOREIGN KEY (drop_id) REFERENCES drops(id) ON DELETE CASCADE

---

### `coupon_product_scopes`

```text
coupon_id uuid [PK, FK → coupons.id] NOT NULL
product_id uuid [PK, FK → products.id] NOT NULL
```

Constraints:

- `coupon_product_scopes_coupon_id_fkey`: FOREIGN KEY (coupon_id) REFERENCES coupons(id) ON DELETE CASCADE
- `coupon_product_scopes_product_id_fkey`: FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE

---

### `coupon_redemptions`

```text
id uuid [PK] NOT NULL
coupon_id uuid [FK → coupons.id] NOT NULL
order_id uuid [UK, FK → orders.id] NOT NULL
customer_id uuid [FK → customers.id] NOT NULL
code text NOT NULL
discount integer NOT NULL DEFAULT 0
shipping_discount integer NOT NULL DEFAULT 0
created_at timestamp with time zone NOT NULL DEFAULT now()
```

Constraints:

- `coupon_redemptions_coupon_id_customer_id_order_id_key`: UNIQUE (coupon_id, customer_id, order_id)
- `coupon_redemptions_order_id_key`: UNIQUE (order_id)
- `coupon_redemptions_coupon_id_fkey`: FOREIGN KEY (coupon_id) REFERENCES coupons(id) ON DELETE RESTRICT
- `coupon_redemptions_customer_id_fkey`: FOREIGN KEY (customer_id) REFERENCES customers(id) ON DELETE RESTRICT
- `coupon_redemptions_order_id_fkey`: FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE RESTRICT
- `coupon_redemptions_discount_check`: CHECK ((discount >= 0))
- `coupon_redemptions_shipping_discount_check`: CHECK ((shipping_discount >= 0))

Indexes:

- `idx_coupon_redemptions_customer`: CREATE INDEX idx_coupon_redemptions_customer ON public.coupon_redemptions USING btree (coupon_id, customer_id)

---

### `coupons`

```text
id uuid [PK] NOT NULL
code text [UK] NOT NULL
discount_type text NOT NULL
value integer NOT NULL
max_discount integer NULL
minimum_subtotal integer NOT NULL DEFAULT 0
starts_at timestamp with time zone NULL
ends_at timestamp with time zone NULL
usage_limit integer NULL
per_customer_limit integer NULL
active boolean NOT NULL DEFAULT true
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
eligible_order_types text[] NOT NULL DEFAULT ARRAY['ready_stock'::text]
reduces_required_advance boolean NOT NULL DEFAULT false
```

Constraints:

- `coupons_code_key`: UNIQUE (code)
- `coupons_check`: CHECK (((ends_at IS NULL) OR (starts_at IS NULL) OR (ends_at > starts_at)))
- `coupons_check1`: CHECK (((discount_type <> 'percentage'::text) OR ((value >= 1) AND (value <= 100))))
- `coupons_check2`: CHECK (((discount_type <> 'fixed'::text) OR (value > 0)))
- `coupons_check3`: CHECK (((discount_type <> 'free_shipping'::text) OR (value = 0)))
- `coupons_discount_type_check`: CHECK ((discount_type = ANY (ARRAY['percentage'::text, 'fixed'::text, 'free_shipping'::text])))
- `coupons_max_discount_check`: CHECK (((max_discount IS NULL) OR (max_discount >= 0)))
- `coupons_minimum_subtotal_check`: CHECK ((minimum_subtotal >= 0))
- `coupons_per_customer_limit_check`: CHECK (((per_customer_limit IS NULL) OR (per_customer_limit > 0)))
- `coupons_usage_limit_check`: CHECK (((usage_limit IS NULL) OR (usage_limit > 0)))
- `coupons_value_check`: CHECK ((value >= 0))

Indexes:

- `idx_coupons_active_window`: CREATE INDEX idx_coupons_active_window ON public.coupons USING btree (active, starts_at, ends_at)

---

### `courier_events`

```text
id uuid [PK] NOT NULL
provider text NOT NULL
delivery_id uuid [FK → deliveries.id] NULL
order_id uuid [FK → orders.id] NULL
consignment_id text NULL
merchant_order_id text NULL
event_name text NOT NULL
provider_status text NULL
provider_timestamp timestamp with time zone NULL
payload jsonb NOT NULL
collected_amount integer NULL
invoice_id text NULL
return_reference text NULL
deduplication_hash text [UK] NOT NULL
processing_state text NOT NULL DEFAULT 'pending'::text
processing_error text NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
processed_at timestamp with time zone NULL
reason text NULL
return_type text NULL
delivery_fee integer NULL
```

Constraints:

- `courier_events_deduplication_hash_key`: UNIQUE (deduplication_hash)
- `courier_events_delivery_id_fkey`: FOREIGN KEY (delivery_id) REFERENCES deliveries(id) ON DELETE RESTRICT
- `courier_events_order_id_fkey`: FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE RESTRICT
- `courier_events_collected_amount_check`: CHECK ((collected_amount >= 0))
- `courier_events_delivery_fee_check`: CHECK ((delivery_fee >= 0))
- `courier_events_processing_state_check`: CHECK ((processing_state = ANY (ARRAY['pending'::text, 'applied'::text, 'needs_review'::text, 'unmatched'::text])))

Indexes:

- `courier_events_delivery_timeline`: CREATE INDEX courier_events_delivery_timeline ON public.courier_events USING btree (delivery_id, COALESCE(provider_timestamp, created_at), created_at)
- `courier_events_pending`: CREATE INDEX courier_events_pending ON public.courier_events USING btree (processing_state) WHERE (processing_state = 'pending'::text)

---

### `courier_tokens`

```text
provider text [PK] NOT NULL
encrypted_access_token bytea NOT NULL
encrypted_refresh_token bytea NULL
expires_at timestamp with time zone NOT NULL
updated_at timestamp with time zone NOT NULL DEFAULT now()
```

---

### `customer_notices`

```text
id uuid [PK] NOT NULL
outbox_event_id uuid [FK → outbox_events.id] NOT NULL
customer_id uuid [FK → customers.id] NULL
order_id uuid [FK → orders.id] NULL
drop_id uuid [FK → drops.id] NULL
event_type text NOT NULL
channel text NOT NULL
destination text NOT NULL
payload jsonb NOT NULL
status text NOT NULL
attempt_count integer NOT NULL DEFAULT 0
next_attempt_at timestamp with time zone NOT NULL DEFAULT now()
last_error text NULL
delivered_at timestamp with time zone NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
```

Constraints:

- `customer_notices_customer_id_fkey`: FOREIGN KEY (customer_id) REFERENCES customers(id) ON DELETE SET NULL
- `customer_notices_drop_id_fkey`: FOREIGN KEY (drop_id) REFERENCES drops(id) ON DELETE SET NULL
- `customer_notices_order_id_fkey`: FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE SET NULL
- `customer_notices_outbox_event_id_fkey`: FOREIGN KEY (outbox_event_id) REFERENCES outbox_events(id) ON DELETE RESTRICT
- `customer_notices_channel_check`: CHECK ((channel = ANY (ARRAY['sms'::text, 'email'::text])))
- `customer_notices_status_check`: CHECK ((status = ANY (ARRAY['pending'::text, 'processing'::text, 'delivered'::text, 'failed'::text, 'dead'::text])))

Indexes:

- `idx_customer_notice_event_destination`: CREATE UNIQUE INDEX idx_customer_notice_event_destination ON public.customer_notices USING btree (outbox_event_id, channel, destination)
- `idx_customer_notices_due`: CREATE INDEX idx_customer_notices_due ON public.customer_notices USING btree (next_attempt_at) WHERE (status = ANY (ARRAY['pending'::text, 'failed'::text]))

---

### `customer_auth_challenges`

```text
id uuid [PK] NOT NULL DEFAULT gen_random_uuid()
customer_id uuid [FK → customers.id] NULL
registration_id uuid [FK → customer_registrations.id] NULL
destination_normalized text NOT NULL
purpose text NOT NULL
code_digest bytea NOT NULL
request_ip inet NULL
attempts integer NOT NULL DEFAULT 0
max_attempts integer NOT NULL DEFAULT 3
expires_at timestamp with time zone NOT NULL
resend_available_at timestamp with time zone NOT NULL
consumed_at timestamp with time zone NULL
invalidated_at timestamp with time zone NULL
decoy boolean NOT NULL DEFAULT false
created_at timestamp with time zone NOT NULL DEFAULT now()
```

Indexes:

- destination, purpose, and newest challenge
- request IP and creation time
- expiry cleanup

`customer_registrations` stores expiring pending name/email/phone and bcrypt password hashes. `customer_password_reset_sessions` stores expiring, single-use opaque-token digests. Neither challenge table stores plaintext OTPs or reset tokens.

---

### `customers`

```text
id uuid [PK] NOT NULL
name text NULL
phone_raw text NOT NULL
phone_normalized text [UK] NOT NULL
email text NULL
email_normalized text [UK] NULL
password_hash text NULL
email_verified_at timestamp with time zone NULL
last_login_at timestamp with time zone NULL
auth_status text NOT NULL DEFAULT 'active'
auth_version bigint NOT NULL DEFAULT 1
default_district text NULL
default_area text NULL
default_address text NULL
failed_delivery_count integer NOT NULL DEFAULT 0
successful_order_count integer NOT NULL DEFAULT 0
notes text NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
```

Constraints:

- `customers_phone_normalized_key`: UNIQUE (phone_normalized)
- `customers_failed_delivery_count_check`: CHECK ((failed_delivery_count >= 0))
- `customers_successful_order_count_check`: CHECK ((successful_order_count >= 0))
- `customers_auth_status_check`: CHECK (auth_status IN ('active', 'disabled'))
- `customers_auth_version_check`: CHECK (auth_version > 0)

Indexes:

- `idx_customers_phone_normalized`: CREATE INDEX idx_customers_phone_normalized ON public.customers USING btree (phone_normalized)
- `uq_customers_email_normalized`: partial unique index for non-null normalized email

---

### `deliveries`

```text
id uuid [PK] NOT NULL
order_id uuid [UK, FK → orders.id] NOT NULL
status text NOT NULL
provider text NULL
consignment_id text NULL
dispatched_at timestamp with time zone NULL
delivered_at timestamp with time zone NULL
returned_at timestamp with time zone NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
booking_state text NOT NULL DEFAULT 'unbooked'::text
booking_idempotency_key text NULL
latest_provider_status text NULL
provider_store_id bigint NULL
provider_city_id bigint NULL
provider_zone_id bigint NULL
provider_area_id bigint NULL
delivery_type integer NULL
shipment_weight_grams integer NULL
cod_amount integer NULL
quoted_courier_fee integer NULL
actual_courier_fee integer NULL
special_instructions text NULL
booked_at timestamp with time zone NULL
provider_updated_at timestamp with time zone NULL
reconciliation_required boolean NOT NULL DEFAULT false
reconciliation_reason text NULL
```

Constraints:

- `deliveries_order_id_key`: UNIQUE (order_id)
- `deliveries_order_id_fkey`: FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE RESTRICT
- `deliveries_actual_courier_fee_check`: CHECK ((actual_courier_fee >= 0))
- `deliveries_booking_state_check`: CHECK ((booking_state = ANY (ARRAY['unbooked'::text, 'requesting'::text, 'booked'::text, 'unknown'::text, 'failed'::text])))
- `deliveries_cod_amount_check`: CHECK ((cod_amount >= 0))
- `deliveries_delivery_type_check`: CHECK ((delivery_type = ANY (ARRAY[48, 12])))
- `deliveries_quoted_courier_fee_check`: CHECK ((quoted_courier_fee >= 0))
- `deliveries_shipment_weight_grams_check`: CHECK ((shipment_weight_grams > 0))
- `deliveries_status_check`: CHECK ((status = ANY (ARRAY['ready'::text, 'dispatched'::text, 'failed'::text, 'delivered'::text, 'returned'::text])))

Indexes:

- `deliveries_booking_key_unique`: CREATE UNIQUE INDEX deliveries_booking_key_unique ON public.deliveries USING btree (booking_idempotency_key) WHERE (booking_idempotency_key IS NOT NULL)
- `deliveries_provider_consignment_unique`: CREATE UNIQUE INDEX deliveries_provider_consignment_unique ON public.deliveries USING btree (provider, consignment_id) WHERE ((provider IS NOT NULL) AND (consignment_id IS NOT NULL))

---

### `delivery_attempts`

```text
id uuid [PK] NOT NULL
delivery_id uuid [FK → deliveries.id] NOT NULL
order_id uuid [FK → orders.id] NOT NULL
attempt_number integer NOT NULL
status text NOT NULL
failure_reason text NULL
idempotency_key text [UK] NOT NULL
actor_type text NOT NULL
actor_id uuid NULL
attempted_at timestamp with time zone NOT NULL DEFAULT now()
failed_at timestamp with time zone NULL
succeeded_at timestamp with time zone NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
```

Constraints:

- `delivery_attempts_delivery_id_attempt_number_key`: UNIQUE (delivery_id, attempt_number)
- `delivery_attempts_idempotency_key_key`: UNIQUE (idempotency_key)
- `delivery_attempts_delivery_id_fkey`: FOREIGN KEY (delivery_id) REFERENCES deliveries(id) ON DELETE RESTRICT
- `delivery_attempts_order_id_fkey`: FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE RESTRICT
- `delivery_attempts_attempt_number_check`: CHECK ((attempt_number > 0))
- `delivery_attempts_status_check`: CHECK ((status = ANY (ARRAY['in_transit'::text, 'failed'::text, 'succeeded'::text])))

Indexes:

- `idx_delivery_attempts_order`: CREATE INDEX idx_delivery_attempts_order ON public.delivery_attempts USING btree (order_id, created_at DESC)
- `idx_delivery_attempts_pending`: CREATE INDEX idx_delivery_attempts_pending ON public.delivery_attempts USING btree (status) WHERE (status = 'in_transit'::text)

---

### `drop_products`

```text
id uuid [PK] NOT NULL
drop_id uuid [FK → drops.id] NOT NULL
product_id uuid [FK → products.id] NOT NULL
sort_order integer NOT NULL DEFAULT 0
featured boolean NOT NULL DEFAULT false
drop_price integer NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
production_minimum integer NULL
```

Constraints:

- `drop_products_drop_id_fkey`: FOREIGN KEY (drop_id) REFERENCES drops(id) ON DELETE CASCADE
- `drop_products_product_id_fkey`: FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE RESTRICT
- `drop_products_drop_price_check`: CHECK (((drop_price IS NULL) OR (drop_price >= 0)))
- `drop_products_production_minimum_check`: CHECK (((production_minimum IS NULL) OR (production_minimum > 0)))

Indexes:

- `idx_drop_products_drop_product`: CREATE UNIQUE INDEX idx_drop_products_drop_product ON public.drop_products USING btree (drop_id, product_id)
- `idx_drop_products_product_id`: CREATE INDEX idx_drop_products_product_id ON public.drop_products USING btree (product_id)

---

### `drop_term_products`

```text
id uuid [PK] NOT NULL
term_version_id uuid [FK → drop_term_versions.id] NOT NULL
product_id uuid [FK → products.id] NOT NULL
production_minimum integer NOT NULL
sort_order integer NOT NULL DEFAULT 0
featured boolean NOT NULL DEFAULT false
product_name_snapshot text NOT NULL
```

Constraints:

- `drop_term_products_term_version_id_product_id_key`: UNIQUE (term_version_id, product_id)
- `drop_term_products_product_id_fkey`: FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE RESTRICT
- `drop_term_products_term_version_id_fkey`: FOREIGN KEY (term_version_id) REFERENCES drop_term_versions(id) ON DELETE RESTRICT
- `drop_term_products_production_minimum_check`: CHECK ((production_minimum > 0))

Indexes:

- `idx_drop_term_products_product`: CREATE INDEX idx_drop_term_products_product ON public.drop_term_products USING btree (product_id)

---

### `drop_term_variants`

```text
id uuid [PK] NOT NULL
term_product_id uuid [FK → drop_term_products.id] NOT NULL
variant_id uuid [FK → product_variants.id] NOT NULL
sku_snapshot text NOT NULL
preorder_price integer NOT NULL
required_advance integer NOT NULL
```

Constraints:

- `drop_term_variants_term_product_id_variant_id_key`: UNIQUE (term_product_id, variant_id)
- `drop_term_variants_term_product_id_fkey`: FOREIGN KEY (term_product_id) REFERENCES drop_term_products(id) ON DELETE RESTRICT
- `drop_term_variants_variant_id_fkey`: FOREIGN KEY (variant_id) REFERENCES product_variants(id) ON DELETE RESTRICT
- `drop_term_variants_check`: CHECK (((required_advance >= 0) AND (required_advance <= preorder_price)))
- `drop_term_variants_preorder_price_check`: CHECK ((preorder_price >= 0))

Indexes:

- `idx_drop_term_variants_variant`: CREATE INDEX idx_drop_term_variants_variant ON public.drop_term_variants USING btree (variant_id)

---

### `drop_term_versions`

```text
id uuid [PK] NOT NULL
drop_id uuid [FK → drops.id] NOT NULL
version integer NOT NULL
state text NOT NULL
starts_at timestamp with time zone NOT NULL
closes_at timestamp with time zone NOT NULL
estimated_delivery_start date NOT NULL
estimated_delivery_end date NOT NULL
payment_rule text NOT NULL
correction_window_minutes integer NOT NULL
reason text NULL
actor_id uuid [FK → users.id] NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
```

Constraints:

- `drop_term_versions_drop_id_version_key`: UNIQUE (drop_id, version)
- `drop_term_versions_actor_id_fkey`: FOREIGN KEY (actor_id) REFERENCES users(id) ON DELETE SET NULL
- `drop_term_versions_drop_id_fkey`: FOREIGN KEY (drop_id) REFERENCES drops(id) ON DELETE RESTRICT
- `drop_term_versions_correction_window_minutes_check`: CHECK ((correction_window_minutes > 0))
- `drop_term_versions_state_check`: CHECK ((state = ANY (ARRAY['scheduled'::text, 'active'::text, 'superseded'::text])))
- `drop_term_versions_version_check`: CHECK ((version > 0))

Indexes:

- `idx_drop_term_versions_current`: CREATE UNIQUE INDEX idx_drop_term_versions_current ON public.drop_term_versions USING btree (drop_id) WHERE (state = ANY (ARRAY['scheduled'::text, 'active'::text]))

---

### `drop_variants`

```text
id uuid [PK] NOT NULL
drop_product_id uuid [FK → drop_products.id] NOT NULL
variant_id uuid [FK → product_variants.id] NOT NULL
preorder_price integer NOT NULL
required_advance integer NOT NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
```

Constraints:

- `drop_variants_drop_product_id_variant_id_key`: UNIQUE (drop_product_id, variant_id)
- `drop_variants_drop_product_id_fkey`: FOREIGN KEY (drop_product_id) REFERENCES drop_products(id) ON DELETE CASCADE
- `drop_variants_variant_id_fkey`: FOREIGN KEY (variant_id) REFERENCES product_variants(id) ON DELETE RESTRICT
- `drop_variants_check`: CHECK (((required_advance >= 0) AND (required_advance <= preorder_price)))
- `drop_variants_preorder_price_check`: CHECK ((preorder_price >= 0))

Indexes:

- `idx_drop_variants_variant_id`: CREATE INDEX idx_drop_variants_variant_id ON public.drop_variants USING btree (variant_id)

---

### `drops`

```text
id uuid [PK] NOT NULL
code text [UK] NOT NULL
name text NOT NULL
slug text [UK] NOT NULL
theme text NULL
description text NULL
status text NOT NULL DEFAULT 'draft'::text
starts_at timestamp with time zone NULL
closes_at timestamp with time zone NULL
estimated_production_start date NULL
estimated_delivery_start date NULL
estimated_delivery_end date NULL
payment_rule text NOT NULL DEFAULT 'advance_required'::text
advance_amount integer NULL
minimum_order_threshold integer NULL
social_post_url text NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
correction_window_minutes integer NOT NULL DEFAULT 1440
active_terms_version integer NOT NULL DEFAULT 0
scheduled_at timestamp with time zone NULL
activated_at timestamp with time zone NULL
closed_at timestamp with time zone NULL
finalized_at timestamp with time zone NULL
production_completed_at timestamp with time zone NULL
cancelled_at timestamp with time zone NULL
archived_at timestamp with time zone NULL
```

Constraints:

- `drops_code_key`: UNIQUE (code)
- `drops_slug_key`: UNIQUE (slug)
- `drops_active_terms_version_check`: CHECK ((active_terms_version >= 0))
- `drops_advance_amount_check`: CHECK (((advance_amount IS NULL) OR (advance_amount >= 0)))
- `drops_check`: CHECK (((closes_at IS NULL) OR (starts_at IS NULL) OR (closes_at > starts_at)))
- `drops_check1`: CHECK (((estimated_delivery_end IS NULL) OR (estimated_delivery_start IS NULL) OR (estimated_delivery_end >= estimated_delivery_start)))
- `drops_correction_window_minutes_check`: CHECK ((correction_window_minutes > 0))
- `drops_minimum_order_threshold_check`: CHECK (((minimum_order_threshold IS NULL) OR (minimum_order_threshold > 0)))

Indexes:

- `idx_drops_closes_at`: CREATE INDEX idx_drops_closes_at ON public.drops USING btree (closes_at)
- `idx_drops_starts_at`: CREATE INDEX idx_drops_starts_at ON public.drops USING btree (starts_at)
- `idx_drops_status`: CREATE INDEX idx_drops_status ON public.drops USING btree (status)
- `idx_drops_window_worker`: CREATE INDEX idx_drops_window_worker ON public.drops USING btree (status, starts_at, closes_at)

---

### `financial_document_counters`

```text
document_type text [PK] NOT NULL
document_year integer [PK] NOT NULL
last_value bigint NOT NULL
```

Constraints:

- `financial_document_counters_last_value_check`: CHECK ((last_value > 0))

---

### `financial_document_events`

```text
id uuid [PK] NOT NULL
document_id uuid [FK → financial_documents.id] NOT NULL
event_type text NOT NULL
from_status text NULL
to_status text NOT NULL
reason text NULL
actor_type text NOT NULL
actor_id uuid NULL
occurred_at timestamp with time zone NOT NULL DEFAULT now()
```

Constraints:

- `financial_document_events_document_id_fkey`: FOREIGN KEY (document_id) REFERENCES financial_documents(id) ON DELETE RESTRICT
- `financial_document_events_actor_type_check`: CHECK ((actor_type = ANY (ARRAY['customer'::text, 'admin'::text, 'system'::text, 'courier'::text])))

Indexes:

- `financial_document_events_document`: CREATE INDEX financial_document_events_document ON public.financial_document_events USING btree (document_id, occurred_at, id)

---

### `financial_documents`

```text
id uuid [PK] NOT NULL
order_id uuid [FK → orders.id] NOT NULL
payment_id uuid [FK → payments.id] NULL
parent_document_id uuid [FK → financial_documents.id] NULL
document_number text [UK] NOT NULL
document_type text NOT NULL
status text NOT NULL
currency text NOT NULL DEFAULT 'BDT'::text
amount integer NOT NULL
reason text NULL
snapshot jsonb NOT NULL
content_hash text NOT NULL
template_version text NOT NULL
idempotency_key text [UK] NOT NULL
issued_at timestamp with time zone NOT NULL
voided_at timestamp with time zone NULL
reversed_at timestamp with time zone NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
```

Constraints:

- `financial_documents_document_number_key`: UNIQUE (document_number)
- `financial_documents_idempotency_key_key`: UNIQUE (idempotency_key)
- `financial_documents_order_id_fkey`: FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE RESTRICT
- `financial_documents_parent_document_id_fkey`: FOREIGN KEY (parent_document_id) REFERENCES financial_documents(id) ON DELETE RESTRICT
- `financial_documents_payment_id_fkey`: FOREIGN KEY (payment_id) REFERENCES payments(id) ON DELETE RESTRICT
- `financial_documents_amount_check`: CHECK ((amount >= 0))
- `financial_documents_currency_check`: CHECK ((currency = 'BDT'::text))
- `financial_documents_document_type_check`: CHECK ((document_type = ANY (ARRAY['invoice'::text, 'receipt'::text, 'credit_note'::text, 'refund_receipt'::text])))
- `financial_documents_status_check`: CHECK ((status = ANY (ARRAY['due'::text, 'partially_paid'::text, 'paid'::text, 'partially_credited'::text, 'credited'::text, 'issued'::text, 'void'::text, 'reversed'::text])))

Indexes:

- `financial_documents_one_invoice_per_order`: CREATE UNIQUE INDEX financial_documents_one_invoice_per_order ON public.financial_documents USING btree (order_id) WHERE (document_type = 'invoice'::text)
- `financial_documents_one_receipt_per_payment`: CREATE UNIQUE INDEX financial_documents_one_receipt_per_payment ON public.financial_documents USING btree (payment_id) WHERE ((payment_id IS NOT NULL) AND (document_type = ANY (ARRAY['receipt'::text, 'refund_receipt'::text])))
- `financial_documents_order_issued`: CREATE INDEX financial_documents_order_issued ON public.financial_documents USING btree (order_id, issued_at, id)
- `financial_documents_parent`: CREATE INDEX financial_documents_parent ON public.financial_documents USING btree (parent_document_id) WHERE (parent_document_id IS NOT NULL)

---

### `hero_slides`

```text
id uuid [PK] NOT NULL
desktop_object_key text NULL
desktop_image_url text NULL
mobile_object_key text NULL
mobile_image_url text NULL
alt_text text NOT NULL DEFAULT ''::text
destination_url text NOT NULL
sort_order integer NOT NULL DEFAULT 0
status text NOT NULL DEFAULT 'inactive'::text
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
deleted_at timestamp with time zone NULL
```

Constraints:

- `hero_slides_sort_order_check`: CHECK ((sort_order >= 0))
- `hero_slides_status_check`: CHECK ((status = ANY (ARRAY['active'::text, 'inactive'::text])))

Indexes:

- `idx_hero_slides_desktop_object_key`: CREATE UNIQUE INDEX idx_hero_slides_desktop_object_key ON public.hero_slides USING btree (desktop_object_key) WHERE ((desktop_object_key IS NOT NULL) AND (desktop_object_key <> ''::text))
- `idx_hero_slides_mobile_object_key`: CREATE UNIQUE INDEX idx_hero_slides_mobile_object_key ON public.hero_slides USING btree (mobile_object_key) WHERE ((mobile_object_key IS NOT NULL) AND (mobile_object_key <> ''::text))
- `idx_hero_slides_public_order`: CREATE INDEX idx_hero_slides_public_order ON public.hero_slides USING btree (status, sort_order, created_at) WHERE (deleted_at IS NULL)

---

### `idempotency_records`

```text
key text [PK] NOT NULL
operation text NOT NULL
request_hash text NOT NULL
resource_type text NULL
resource_id uuid NULL
response_status integer NULL
response_body jsonb NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
```

---

### `inventory_balances`

```text
variant_id uuid [PK, FK → product_variants.id] NOT NULL
location_id uuid [PK, FK → inventory_locations.id] NOT NULL
on_hand_quantity integer NOT NULL DEFAULT 0
reserved_quantity integer NOT NULL DEFAULT 0
updated_at timestamp with time zone NOT NULL DEFAULT now()
```

Constraints:

- `inventory_balances_location_id_fkey`: FOREIGN KEY (location_id) REFERENCES inventory_locations(id) ON DELETE RESTRICT
- `inventory_balances_variant_id_fkey`: FOREIGN KEY (variant_id) REFERENCES product_variants(id) ON DELETE RESTRICT
- `inventory_balances_on_hand_quantity_check`: CHECK ((on_hand_quantity >= 0))
- `inventory_balances_reserved_quantity_check`: CHECK ((reserved_quantity >= 0))

---

### `inventory_locations`

```text
id uuid [PK] NOT NULL
code text [UK] NOT NULL
name text NOT NULL
active boolean NOT NULL DEFAULT true
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
```

Constraints:

- `inventory_locations_code_key`: UNIQUE (code)

---

### `inventory_movements`

```text
id uuid [PK] NOT NULL
variant_id uuid [FK → product_variants.id] NOT NULL
location_id uuid [FK → inventory_locations.id] NOT NULL
quantity_delta integer NOT NULL
reason text NOT NULL
note text NULL
source_type text NULL
source_id uuid NULL
actor_type text NOT NULL
actor_id uuid NULL
idempotency_key text [UK] NOT NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
resulting_on_hand_quantity integer NOT NULL
```

Constraints:

- `inventory_movements_idempotency_key_key`: UNIQUE (idempotency_key)
- `inventory_movements_location_id_fkey`: FOREIGN KEY (location_id) REFERENCES inventory_locations(id) ON DELETE RESTRICT
- `inventory_movements_variant_id_fkey`: FOREIGN KEY (variant_id) REFERENCES product_variants(id) ON DELETE RESTRICT
- `inventory_movements_actor_type_check`: CHECK ((actor_type = ANY (ARRAY['customer'::text, 'admin'::text, 'system'::text, 'courier'::text])))
- `inventory_movements_quantity_delta_check`: CHECK ((quantity_delta <> 0))
- `inventory_movements_reason_check`: CHECK ((reason = ANY (ARRAY['initial_stock'::text, 'restock'::text, 'correction_increase'::text, 'correction_decrease'::text, 'dispatch'::text, 'return_to_stock'::text, 'damage'::text, 'loss'::text])))
- `inventory_movements_resulting_on_hand_nonnegative`: CHECK ((resulting_on_hand_quantity >= 0))

---

### `lifecycle_transitions`

```text
id uuid [PK] NOT NULL
aggregate_type text NOT NULL
aggregate_id uuid NOT NULL
from_state text NULL
to_state text NOT NULL
reason text NULL
actor_type text NOT NULL
actor_id uuid NULL
idempotency_key text NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
request_hash text NOT NULL DEFAULT ''::text
```

Constraints:

- `lifecycle_transitions_actor_type_check`: CHECK ((actor_type = ANY (ARRAY['customer'::text, 'admin'::text, 'system'::text, 'courier'::text])))

Indexes:

- `idx_lifecycle_transitions_idempotency`: CREATE UNIQUE INDEX idx_lifecycle_transitions_idempotency ON public.lifecycle_transitions USING btree (idempotency_key) WHERE (idempotency_key IS NOT NULL)

---

### `order_items`

```text
id uuid [PK] NOT NULL
order_id uuid [FK → orders.id] NOT NULL
product_id uuid [FK → products.id] NULL
variant_id uuid [FK → product_variants.id] NULL
drop_id uuid [FK → drops.id] NULL
product_name_snapshot text NOT NULL
variant_label_snapshot text NULL
tshirt_type_snapshot text NULL
size_snapshot text NULL
color_snapshot text NULL
unit_price integer NOT NULL
quantity integer NOT NULL
line_total integer NOT NULL
fulfillment_type text NOT NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
unit_shipping_weight_grams integer NULL
drop_term_variant_id uuid [FK → drop_term_variants.id] NULL
required_advance_snapshot integer NOT NULL DEFAULT 0
cancelled_quantity integer NOT NULL DEFAULT 0
allocated_quantity integer NOT NULL DEFAULT 0
```

Constraints:

- `order_items_drop_id_fkey`: FOREIGN KEY (drop_id) REFERENCES drops(id) ON DELETE SET NULL
- `order_items_drop_term_variant_id_fkey`: FOREIGN KEY (drop_term_variant_id) REFERENCES drop_term_variants(id) ON DELETE RESTRICT
- `order_items_order_id_fkey`: FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE CASCADE
- `order_items_product_id_fkey`: FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE SET NULL
- `order_items_variant_id_fkey`: FOREIGN KEY (variant_id) REFERENCES product_variants(id) ON DELETE SET NULL
- `order_items_check`: CHECK (((cancelled_quantity >= 0) AND (cancelled_quantity <= quantity)))
- `order_items_check1`: CHECK (((allocated_quantity >= 0) AND (allocated_quantity <= quantity)))
- `order_items_line_total_check`: CHECK ((line_total >= 0))
- `order_items_quantity_check`: CHECK ((quantity > 0))
- `order_items_required_advance_snapshot_check`: CHECK ((required_advance_snapshot >= 0))
- `order_items_unit_price_check`: CHECK ((unit_price >= 0))
- `order_items_unit_shipping_weight_grams_check`: CHECK ((unit_shipping_weight_grams > 0))

Indexes:

- `idx_order_items_drop_id`: CREATE INDEX idx_order_items_drop_id ON public.order_items USING btree (drop_id)
- `idx_order_items_fulfillment_type`: CREATE INDEX idx_order_items_fulfillment_type ON public.order_items USING btree (fulfillment_type)
- `idx_order_items_order_id`: CREATE INDEX idx_order_items_order_id ON public.order_items USING btree (order_id)
- `idx_order_items_product_id`: CREATE INDEX idx_order_items_product_id ON public.order_items USING btree (product_id)
- `idx_order_items_variant_id`: CREATE INDEX idx_order_items_variant_id ON public.order_items USING btree (variant_id)

---

### `order_number_counters`

```text
order_date date [PK] NOT NULL
last_value bigint NOT NULL
```

Constraints:

- `order_number_counters_last_value_check`: CHECK ((last_value > 0))

---

### `orders`

```text
id uuid [PK] NOT NULL
order_number text [UK] NOT NULL
customer_id uuid [FK → customers.id] NULL
customer_name text NOT NULL
customer_phone_raw text NOT NULL
customer_phone_normalized text NOT NULL
customer_email text NULL
delivery_address text NOT NULL
district text NULL
area text NULL
source_platform text NULL
source_ref text NULL
utm_source text NULL
utm_medium text NULL
utm_campaign text NULL
order_type text NOT NULL
subtotal integer NOT NULL
delivery_charge integer NOT NULL DEFAULT 0
discount integer NOT NULL DEFAULT 0
total integer NOT NULL
advance_required integer NOT NULL DEFAULT 0
amount_due integer NOT NULL DEFAULT 0
payment_plan text NOT NULL
primary_payment_method text NULL
remaining_payment_method text NULL
payment_status text NOT NULL DEFAULT 'unpaid'::text
order_status text NOT NULL DEFAULT 'pending_confirmation'::text
delivery_status text NOT NULL DEFAULT 'not_ready'::text
notes_customer text NULL
notes_admin text NULL
confirmed_at timestamp with time zone NULL
cancelled_at timestamp with time zone NULL
completed_at timestamp with time zone NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
delivery_zone text NOT NULL DEFAULT 'inside_dhaka'::text
rounding_adjustment integer NOT NULL DEFAULT 0
coupon_id uuid [FK → coupons.id] NULL
coupon_code text NULL
coupon_type text NULL
coupon_discount integer NOT NULL DEFAULT 0
coupon_shipping_discount integer NOT NULL DEFAULT 0
billing_name text NULL
billing_address text NULL
substitution_adjustment integer NOT NULL DEFAULT 0
```

Constraints:

- `orders_order_number_key`: UNIQUE (order_number)
- `orders_coupon_id_fkey`: FOREIGN KEY (coupon_id) REFERENCES coupons(id) ON DELETE SET NULL
- `orders_customer_id_fkey`: FOREIGN KEY (customer_id) REFERENCES customers(id) ON DELETE SET NULL
- `orders_advance_required_check`: CHECK ((advance_required >= 0))
- `orders_amount_due_check`: CHECK ((amount_due >= 0))
- `orders_coupon_discount_check`: CHECK ((coupon_discount >= 0))
- `orders_coupon_shipping_discount_check`: CHECK ((coupon_shipping_discount >= 0))
- `orders_delivery_charge_check`: CHECK ((delivery_charge >= 0))
- `orders_discount_check`: CHECK ((discount >= 0))
- `orders_substitution_adjustment_check`: CHECK ((substitution_adjustment <= 0))
- `orders_subtotal_check`: CHECK ((subtotal >= 0))
- `orders_total_check`: CHECK ((total >= 0))

Indexes:

- `idx_orders_coupon_id`: CREATE INDEX idx_orders_coupon_id ON public.orders USING btree (coupon_id)
- `idx_orders_created_at`: CREATE INDEX idx_orders_created_at ON public.orders USING btree (created_at)
- `idx_orders_customer_id`: CREATE INDEX idx_orders_customer_id ON public.orders USING btree (customer_id)
- `idx_orders_customer_phone_normalized`: CREATE INDEX idx_orders_customer_phone_normalized ON public.orders USING btree (customer_phone_normalized)
- `idx_orders_delivery_status`: CREATE INDEX idx_orders_delivery_status ON public.orders USING btree (delivery_status)
- `idx_orders_delivery_zone`: CREATE INDEX idx_orders_delivery_zone ON public.orders USING btree (delivery_zone)
- `idx_orders_order_number`: CREATE INDEX idx_orders_order_number ON public.orders USING btree (order_number)
- `idx_orders_order_status`: CREATE INDEX idx_orders_order_status ON public.orders USING btree (order_status)
- `idx_orders_payment_status`: CREATE INDEX idx_orders_payment_status ON public.orders USING btree (payment_status)

---

### `outbox_events`

```text
id uuid [PK] NOT NULL
event_type text NOT NULL
aggregate_type text NOT NULL
aggregate_id uuid NOT NULL
payload jsonb NOT NULL
occurred_at timestamp with time zone NOT NULL DEFAULT now()
processed_at timestamp with time zone NULL
```

Indexes:

- `idx_outbox_unprocessed`: CREATE INDEX idx_outbox_unprocessed ON public.outbox_events USING btree (occurred_at) WHERE (processed_at IS NULL)

---

### `payment_attempt_commands`

```text
id uuid [PK] NOT NULL
payment_attempt_id uuid [FK → payment_attempts.id] NOT NULL
idempotency_key text [UK] NOT NULL
operation text NOT NULL
request_hash text NOT NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
```

Constraints:

- `payment_attempt_commands_idempotency_key_key`: UNIQUE (idempotency_key)
- `payment_attempt_commands_payment_attempt_id_fkey`: FOREIGN KEY (payment_attempt_id) REFERENCES payment_attempts(id) ON DELETE RESTRICT
- `payment_attempt_commands_operation_check`: CHECK ((operation = ANY (ARRAY['verify'::text, 'reject'::text])))

Indexes:

- `idx_payment_attempt_commands_attempt`: CREATE INDEX idx_payment_attempt_commands_attempt ON public.payment_attempt_commands USING btree (payment_attempt_id, created_at DESC)

---

### `payment_attempts`

```text
id uuid [PK] NOT NULL
order_id uuid [FK → orders.id] NOT NULL
customer_id uuid [FK → customers.id] NOT NULL
method text NOT NULL
amount integer NOT NULL
currency text NOT NULL DEFAULT 'BDT'::text
sender_phone text NULL
external_reference text NULL
status text NOT NULL
rejection_reason text NULL
verified_payment_id uuid [UK, FK → payments.id] NULL
idempotency_key text [UK] NOT NULL
request_hash text NOT NULL
actor_type text NOT NULL
actor_id uuid NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
rejection_note text NULL
replaces_attempt_id uuid [FK → payment_attempts.id] NULL
correction_deadline timestamp with time zone NULL
```

Constraints:

- `payment_attempts_idempotency_key_key`: UNIQUE (idempotency_key)
- `payment_attempts_verified_payment_id_key`: UNIQUE (verified_payment_id)
- `payment_attempts_customer_id_fkey`: FOREIGN KEY (customer_id) REFERENCES customers(id) ON DELETE RESTRICT
- `payment_attempts_order_id_fkey`: FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE RESTRICT
- `payment_attempts_replaces_attempt_id_fkey`: FOREIGN KEY (replaces_attempt_id) REFERENCES payment_attempts(id) ON DELETE RESTRICT
- `payment_attempts_verified_payment_id_fkey`: FOREIGN KEY (verified_payment_id) REFERENCES payments(id) ON DELETE RESTRICT
- `payment_attempts_actor_type_check`: CHECK ((actor_type = ANY (ARRAY['customer'::text, 'admin'::text, 'system'::text])))
- `payment_attempts_amount_check`: CHECK ((amount > 0))
- `payment_attempts_currency_check`: CHECK ((currency = 'BDT'::text))
- `payment_attempts_rejection_reason_check`: CHECK (((rejection_reason IS NULL) OR (rejection_reason = ANY (ARRAY['wrong_amount'::text, 'transaction_not_found'::text, 'sender_phone_mismatch'::text, 'duplicate_payment'::text, 'suspected_fraud'::text, 'expired_window'::text, 'other'::text]))))
- `payment_attempts_status_check`: CHECK ((status = ANY (ARRAY['submitted'::text, 'verified'::text, 'rejected'::text, 'amount_mismatch'::text, 'expired'::text, 'cancelled'::text])))

Indexes:

- `idx_payment_attempt_replacement`: CREATE UNIQUE INDEX idx_payment_attempt_replacement ON public.payment_attempts USING btree (replaces_attempt_id) WHERE (replaces_attempt_id IS NOT NULL)
- `idx_payment_attempts_external_reference`: CREATE UNIQUE INDEX idx_payment_attempts_external_reference ON public.payment_attempts USING btree (method, external_reference) WHERE ((external_reference IS NOT NULL) AND (external_reference <> ''::text))
- `idx_payment_attempts_order`: CREATE INDEX idx_payment_attempts_order ON public.payment_attempts USING btree (order_id, created_at DESC)
- `idx_payment_attempts_status`: CREATE INDEX idx_payment_attempts_status ON public.payment_attempts USING btree (status, created_at DESC)

---

### `payments`

```text
id uuid [PK] NOT NULL
order_id uuid [FK → orders.id] NOT NULL
parent_payment_id uuid [FK → payments.id] NULL
kind text NOT NULL
amount integer NOT NULL
currency text NOT NULL DEFAULT 'BDT'::text
method text NOT NULL
status text NOT NULL
external_reference text NULL
reason text NULL
actor_type text NOT NULL
actor_id uuid NULL
idempotency_key text [UK] NOT NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
request_hash text NOT NULL DEFAULT ''::text
settlement_stage text NULL
```

Constraints:

- `payments_idempotency_key_key`: UNIQUE (idempotency_key)
- `payments_order_id_fkey`: FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE RESTRICT
- `payments_parent_payment_id_fkey`: FOREIGN KEY (parent_payment_id) REFERENCES payments(id) ON DELETE RESTRICT
- `payments_actor_type_check`: CHECK ((actor_type = ANY (ARRAY['customer'::text, 'admin'::text, 'system'::text, 'courier'::text])))
- `payments_amount_check`: CHECK ((amount > 0))
- `payments_currency_check`: CHECK ((currency = 'BDT'::text))
- `payments_kind_check`: CHECK ((kind = ANY (ARRAY['payment'::text, 'refund'::text, 'courier_payout'::text])))
- `payments_settlement_stage_check`: CHECK (((settlement_stage IS NULL) OR (settlement_stage = ANY (ARRAY['customer_collected'::text, 'courier_paid_out'::text]))))
- `payments_status_check`: CHECK ((status = ANY (ARRAY['submitted'::text, 'verified'::text, 'rejected'::text, 'completed'::text, 'failed'::text])))

---

### `preorder_cancellation_requests`

```text
id uuid [PK] NOT NULL
order_id uuid [FK → orders.id] NOT NULL
status text NOT NULL
reason text NOT NULL
actor_type text NOT NULL
actor_id uuid NULL
resolved_at timestamp with time zone NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
```

Constraints:

- `preorder_cancellation_requests_order_id_fkey`: FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE RESTRICT
- `preorder_cancellation_requests_actor_type_check`: CHECK ((actor_type = ANY (ARRAY['customer'::text, 'admin'::text, 'system'::text])))
- `preorder_cancellation_requests_status_check`: CHECK ((status = ANY (ARRAY['pending'::text, 'approved'::text, 'rejected'::text, 'superseded'::text])))

Indexes:

- `idx_preorder_cancellation_request_pending`: CREATE UNIQUE INDEX idx_preorder_cancellation_request_pending ON public.preorder_cancellation_requests USING btree (order_id) WHERE (status = 'pending'::text)

---

### `preorder_line_cancellations`

```text
id uuid [PK] NOT NULL
order_item_id uuid [FK → order_items.id] NOT NULL
quantity integer NOT NULL
reason text NOT NULL
actor_type text NOT NULL
actor_id uuid NULL
idempotency_key text [UK] NOT NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
```

Constraints:

- `preorder_line_cancellations_idempotency_key_key`: UNIQUE (idempotency_key)
- `preorder_line_cancellations_order_item_id_fkey`: FOREIGN KEY (order_item_id) REFERENCES order_items(id) ON DELETE RESTRICT
- `preorder_line_cancellations_actor_type_check`: CHECK ((actor_type = ANY (ARRAY['customer'::text, 'admin'::text, 'system'::text])))
- `preorder_line_cancellations_quantity_check`: CHECK ((quantity > 0))

---

### `product_content_sections`

```text
id uuid [PK] NOT NULL
product_id uuid [FK → products.id] NOT NULL
section_type text NOT NULL
title text NOT NULL
body text NOT NULL
sort_order integer NOT NULL DEFAULT 0
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
```

Constraints:

- `product_content_sections_product_id_fkey`: FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE
- `product_content_sections_sort_order_check`: CHECK ((sort_order >= 0))

Indexes:

- `idx_product_content_sections_product_sort`: CREATE INDEX idx_product_content_sections_product_sort ON public.product_content_sections USING btree (product_id, sort_order, created_at)

---

### `product_specifications`

```text
id uuid [PK] NOT NULL
product_id uuid [FK → products.id] NOT NULL
label text NOT NULL
value text NOT NULL
sort_order integer NOT NULL DEFAULT 0
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
```

Constraints:

- `product_specifications_product_id_fkey`: FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE
- `product_specifications_label_check`: trimmed label length is between 1 and 80 characters
- `product_specifications_value_check`: trimmed value length is between 1 and 500 characters
- `product_specifications_sort_order_check`: CHECK (sort_order >= 0)

Indexes:

- `product_specifications_product_label_key`: UNIQUE (product_id, lower(btrim(label)))
- `idx_product_specifications_product_order`: CREATE INDEX product_specifications (product_id, sort_order, created_at)

---

### `product_images`

```text
id uuid [PK] NOT NULL
product_id uuid [FK → products.id] NOT NULL
object_key text NOT NULL
url text NOT NULL
alt_text text NULL
image_type text NOT NULL
sort_order integer NOT NULL DEFAULT 0
is_primary boolean NOT NULL DEFAULT false
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
deleted_at timestamp with time zone NULL
```

Constraints:

- `product_images_product_id_fkey`: FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE

Indexes:

- `idx_product_images_active_object_key`: CREATE UNIQUE INDEX idx_product_images_active_object_key ON public.product_images USING btree (object_key) WHERE (deleted_at IS NULL)
- `idx_product_images_deleted_at`: CREATE INDEX idx_product_images_deleted_at ON public.product_images USING btree (deleted_at)
- `idx_product_images_one_primary`: CREATE UNIQUE INDEX idx_product_images_one_primary ON public.product_images USING btree (product_id) WHERE ((is_primary = true) AND (deleted_at IS NULL))
- `idx_product_images_product_id`: CREATE INDEX idx_product_images_product_id ON public.product_images USING btree (product_id)
- `idx_product_images_product_sort`: CREATE INDEX idx_product_images_product_sort ON public.product_images USING btree (product_id, sort_order)

---

### `product_option_values`

```text
id uuid [PK] NOT NULL
product_option_id uuid [FK → product_options.id] NOT NULL
label text NOT NULL
swatch_hex text NULL
image_url text NULL
sort_order integer NOT NULL DEFAULT 0
active boolean NOT NULL DEFAULT true
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
```

Constraints:

- `product_option_values_product_option_id_label_key`: UNIQUE (product_option_id, label)
- `product_option_values_product_option_id_fkey`: FOREIGN KEY (product_option_id) REFERENCES product_options(id) ON DELETE RESTRICT

---

### `product_options`

```text
id uuid [PK] NOT NULL
product_id uuid [FK → products.id] NOT NULL
name text NOT NULL
presentation_type text NOT NULL DEFAULT 'text'::text
sort_order integer NOT NULL DEFAULT 0
active boolean NOT NULL DEFAULT true
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
```

Constraints:

- `product_options_product_id_name_key`: UNIQUE (product_id, name)
- `product_options_product_id_fkey`: FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE RESTRICT
- `product_options_presentation_type_check`: CHECK ((presentation_type = ANY (ARRAY['text'::text, 'color'::text, 'image'::text])))

---

### `product_reviews`

```text
id uuid [PK] NOT NULL
product_id uuid [FK → products.id] NOT NULL
customer_id uuid [FK → customers.id] NOT NULL
customer_name text NOT NULL
location text NULL
rating integer NOT NULL
comment text NOT NULL
status text NOT NULL DEFAULT 'pending'::text
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
```

Constraints:

- `uq_product_reviews_product_customer`: UNIQUE (product_id, customer_id)
- `product_reviews_customer_id_fkey`: FOREIGN KEY (customer_id) REFERENCES customers(id) ON DELETE CASCADE
- `product_reviews_product_id_fkey`: FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE
- `product_reviews_rating_check`: CHECK (((rating >= 1) AND (rating <= 5)))

Indexes:

- `idx_product_reviews_created_at`: CREATE INDEX idx_product_reviews_created_at ON public.product_reviews USING btree (created_at)
- `idx_product_reviews_customer_id`: CREATE INDEX idx_product_reviews_customer_id ON public.product_reviews USING btree (customer_id)
- `idx_product_reviews_product_id`: CREATE INDEX idx_product_reviews_product_id ON public.product_reviews USING btree (product_id)
- `idx_product_reviews_status`: CREATE INDEX idx_product_reviews_status ON public.product_reviews USING btree (status)

---

### `product_sales`

```text
id uuid [PK] NOT NULL
product_id uuid [FK → product_variants.product_id, FK → products.id] NOT NULL
variant_id uuid [FK → product_variants.id] NULL
sale_price integer NOT NULL
label text NOT NULL DEFAULT ''::text
starts_at timestamp with time zone NOT NULL
ends_at timestamp with time zone NOT NULL
active boolean NOT NULL DEFAULT true
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
```

Constraints:

- `product_sales_product_id_fkey`: FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE
- `product_sales_variant_belongs_to_product`: FOREIGN KEY (product_id, variant_id) REFERENCES product_variants(product_id, id) ON DELETE CASCADE
- `product_sales_check`: CHECK ((ends_at > starts_at))
- `product_sales_sale_price_check`: CHECK ((sale_price >= 0))
- `product_sales_no_overlapping_product_windows`: EXCLUDE USING gist (product_id WITH =, tstzrange(starts_at, ends_at, '[)'::text) WITH &&) WHERE ((active AND (variant_id IS NULL)))
- `product_sales_no_overlapping_variant_windows`: EXCLUDE USING gist (variant_id WITH =, tstzrange(starts_at, ends_at, '[)'::text) WITH &&) WHERE ((active AND (variant_id IS NOT NULL)))

Indexes:

- `idx_product_sales_product_window`: CREATE INDEX idx_product_sales_product_window ON public.product_sales USING btree (product_id, active, starts_at, ends_at)
- `idx_product_sales_variant_window`: CREATE INDEX idx_product_sales_variant_window ON public.product_sales USING btree (variant_id, active, starts_at, ends_at) WHERE (variant_id IS NOT NULL)

---

### `product_variants`

```text
id uuid [PK] NOT NULL
product_id uuid [FK → products.id] NOT NULL
price_override integer NULL
active boolean NOT NULL DEFAULT true
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
sku text NULL
combination_key text NULL
shipping_weight_grams integer NULL
```

Constraints:

- `product_variants_product_id_fkey`: FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE RESTRICT
- `product_variants_price_override_check`: CHECK (((price_override IS NULL) OR (price_override >= 0)))
- `product_variants_shipping_weight_grams_check`: CHECK ((shipping_weight_grams > 0))

Indexes:

- `idx_product_variants_active`: CREATE INDEX idx_product_variants_active ON public.product_variants USING btree (active)
- `idx_product_variants_combination`: CREATE UNIQUE INDEX idx_product_variants_combination ON public.product_variants USING btree (product_id, combination_key) WHERE (combination_key IS NOT NULL)
- `idx_product_variants_product_id`: CREATE INDEX idx_product_variants_product_id ON public.product_variants USING btree (product_id)
- `idx_product_variants_sku`: CREATE UNIQUE INDEX idx_product_variants_sku ON public.product_variants USING btree (sku) WHERE (sku IS NOT NULL)

---

### `production_allocations`

```text
id uuid [PK] NOT NULL
production_plan_item_id uuid [FK → production_plan_items.id] NOT NULL
order_item_id uuid [FK → order_items.id] NOT NULL
committed_quantity integer NOT NULL
accepted_quantity integer NOT NULL DEFAULT 0
cancelled_quantity integer NOT NULL DEFAULT 0
priority_at timestamp with time zone NOT NULL
```

Constraints:

- `production_allocations_production_plan_item_id_order_item_i_key`: UNIQUE (production_plan_item_id, order_item_id)
- `production_allocations_order_item_id_fkey`: FOREIGN KEY (order_item_id) REFERENCES order_items(id) ON DELETE RESTRICT
- `production_allocations_production_plan_item_id_fkey`: FOREIGN KEY (production_plan_item_id) REFERENCES production_plan_items(id) ON DELETE RESTRICT
- `production_allocations_check`: CHECK (((accepted_quantity >= 0) AND (accepted_quantity <= committed_quantity)))
- `production_allocations_check1`: CHECK (((cancelled_quantity >= 0) AND (cancelled_quantity <= committed_quantity)))
- `production_allocations_committed_quantity_check`: CHECK ((committed_quantity > 0))

---

### `production_batch_commands`

```text
id uuid [PK] NOT NULL
production_batch_id uuid [FK → production_batches.id] NOT NULL
operation text NOT NULL
idempotency_key text [UK] NOT NULL
request_hash text NOT NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
```

Constraints:

- `production_batch_commands_idempotency_key_key`: UNIQUE (idempotency_key)
- `production_batch_commands_production_batch_id_fkey`: FOREIGN KEY (production_batch_id) REFERENCES production_batches(id) ON DELETE RESTRICT

---

### `production_batch_items`

```text
id uuid [PK] NOT NULL
production_batch_id uuid [FK → production_batches.id] NOT NULL
production_plan_item_id uuid [FK → production_plan_items.id] NOT NULL
committed_quantity integer NOT NULL
accepted_quantity integer NOT NULL DEFAULT 0
rejected_quantity integer NOT NULL DEFAULT 0
surplus_quantity integer NOT NULL DEFAULT 0
```

Constraints:

- `production_batch_items_production_batch_id_production_plan__key`: UNIQUE (production_batch_id, production_plan_item_id)
- `production_batch_items_production_batch_id_fkey`: FOREIGN KEY (production_batch_id) REFERENCES production_batches(id) ON DELETE RESTRICT
- `production_batch_items_production_plan_item_id_fkey`: FOREIGN KEY (production_plan_item_id) REFERENCES production_plan_items(id) ON DELETE RESTRICT
- `production_batch_items_accepted_quantity_check`: CHECK ((accepted_quantity >= 0))
- `production_batch_items_committed_quantity_check`: CHECK ((committed_quantity > 0))
- `production_batch_items_rejected_quantity_check`: CHECK ((rejected_quantity >= 0))
- `production_batch_items_surplus_quantity_check`: CHECK ((surplus_quantity >= 0))

---

### `production_batches`

```text
id uuid [PK] NOT NULL
batch_number text [UK] NOT NULL
drop_id uuid [FK → drops.id] NOT NULL
production_plan_id uuid [FK → production_plans.id] NOT NULL
vendor_id uuid [FK → vendors.id] NOT NULL
replaces_batch_id uuid [FK → production_batches.id] NULL
status text NOT NULL
reason text NULL
started_at timestamp with time zone NULL
completed_at timestamp with time zone NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
```

Constraints:

- `production_batches_batch_number_key`: UNIQUE (batch_number)
- `production_batches_drop_id_fkey`: FOREIGN KEY (drop_id) REFERENCES drops(id) ON DELETE RESTRICT
- `production_batches_production_plan_id_fkey`: FOREIGN KEY (production_plan_id) REFERENCES production_plans(id) ON DELETE RESTRICT
- `production_batches_replaces_batch_id_fkey`: FOREIGN KEY (replaces_batch_id) REFERENCES production_batches(id) ON DELETE RESTRICT
- `production_batches_vendor_id_fkey`: FOREIGN KEY (vendor_id) REFERENCES vendors(id) ON DELETE RESTRICT
- `production_batches_status_check`: CHECK ((status = ANY (ARRAY['draft'::text, 'started'::text, 'completed'::text, 'failed'::text, 'cancelled'::text])))

---

### `production_plan_items`

```text
id uuid [PK] NOT NULL
production_plan_id uuid [FK → production_plans.id] NOT NULL
drop_term_variant_id uuid [FK → drop_term_variants.id] NOT NULL
quantity integer NOT NULL
minimum_decision text NOT NULL
source_price integer NOT NULL
source_required_advance integer NOT NULL
```

Constraints:

- `production_plan_items_production_plan_id_drop_term_variant__key`: UNIQUE (production_plan_id, drop_term_variant_id)
- `production_plan_items_drop_term_variant_id_fkey`: FOREIGN KEY (drop_term_variant_id) REFERENCES drop_term_variants(id) ON DELETE RESTRICT
- `production_plan_items_production_plan_id_fkey`: FOREIGN KEY (production_plan_id) REFERENCES production_plans(id) ON DELETE RESTRICT
- `production_plan_items_minimum_decision_check`: CHECK ((minimum_decision = ANY (ARRAY['met'::text, 'approved_below_minimum'::text])))
- `production_plan_items_quantity_check`: CHECK ((quantity >= 0))
- `production_plan_items_source_price_check`: CHECK ((source_price >= 0))
- `production_plan_items_source_required_advance_check`: CHECK ((source_required_advance >= 0))

---

### `production_plans`

```text
id uuid [PK] NOT NULL
drop_id uuid [FK → drops.id] NOT NULL
term_version_id uuid [FK → drop_term_versions.id] NOT NULL
version integer NOT NULL
status text NOT NULL
reason text NULL
actor_id uuid [FK → users.id] NULL
idempotency_key text [UK] NOT NULL
request_hash text NOT NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
```

Constraints:

- `production_plans_drop_id_version_key`: UNIQUE (drop_id, version)
- `production_plans_idempotency_key_key`: UNIQUE (idempotency_key)
- `production_plans_actor_id_fkey`: FOREIGN KEY (actor_id) REFERENCES users(id) ON DELETE SET NULL
- `production_plans_drop_id_fkey`: FOREIGN KEY (drop_id) REFERENCES drops(id) ON DELETE RESTRICT
- `production_plans_term_version_id_fkey`: FOREIGN KEY (term_version_id) REFERENCES drop_term_versions(id) ON DELETE RESTRICT
- `production_plans_status_check`: CHECK ((status = ANY (ARRAY['active'::text, 'superseded'::text])))
- `production_plans_version_check`: CHECK ((version > 0))

Indexes:

- `idx_production_plans_active`: CREATE UNIQUE INDEX idx_production_plans_active ON public.production_plans USING btree (drop_id) WHERE (status = 'active'::text)

---

### `production_shortages`

```text
id uuid [PK] NOT NULL
production_batch_item_id uuid [UK, FK → production_batch_items.id] NOT NULL
production_plan_item_id uuid [FK → production_plan_items.id] NOT NULL
quantity integer NOT NULL
resolved_quantity integer NOT NULL DEFAULT 0
status text NOT NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
resolved_at timestamp with time zone NULL
```

Constraints:

- `production_shortages_production_batch_item_id_key`: UNIQUE (production_batch_item_id)
- `production_shortages_production_batch_item_id_fkey`: FOREIGN KEY (production_batch_item_id) REFERENCES production_batch_items(id) ON DELETE RESTRICT
- `production_shortages_production_plan_item_id_fkey`: FOREIGN KEY (production_plan_item_id) REFERENCES production_plan_items(id) ON DELETE RESTRICT
- `production_shortages_check`: CHECK (((resolved_quantity >= 0) AND (resolved_quantity <= quantity)))
- `production_shortages_quantity_check`: CHECK ((quantity > 0))
- `production_shortages_status_check`: CHECK ((status = ANY (ARRAY['open'::text, 'resolved'::text, 'cancelled'::text])))

Indexes:

- `idx_production_shortages_open`: CREATE INDEX idx_production_shortages_open ON public.production_shortages USING btree (production_plan_item_id, created_at) WHERE (status = 'open'::text)

---

### `production_substitution_decisions`

```text
id uuid [PK] NOT NULL
substitution_id uuid [FK → production_substitutions.id] NOT NULL
idempotency_key text [UK] NOT NULL
request_hash text NOT NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
decision text NOT NULL
contact_evidence text NOT NULL
reason text NOT NULL
actor_type text NOT NULL
actor_id uuid NULL
```

Constraints:

- `production_substitution_decisions_idempotency_key_key`: UNIQUE (idempotency_key)
- `production_substitution_decisions_substitution_id_fkey`: FOREIGN KEY (substitution_id) REFERENCES production_substitutions(id) ON DELETE RESTRICT
- `production_substitution_decisions_actor_type_check`: CHECK ((actor_type = ANY (ARRAY['customer'::text, 'admin'::text, 'system'::text])))
- `production_substitution_decisions_decision_check`: CHECK ((decision = ANY (ARRAY['accepted'::text, 'wait_replacement'::text, 'cancelled'::text])))

---

### `production_substitutions`

```text
id uuid [PK] NOT NULL
production_allocation_id uuid [FK → production_allocations.id] NOT NULL
replacement_variant_id uuid [FK → product_variants.id] NULL
quantity integer NOT NULL
decision text NOT NULL
price_adjustment integer NOT NULL DEFAULT 0
contact_evidence text NOT NULL
reason text NOT NULL
deadline timestamp with time zone NOT NULL
idempotency_key text [UK] NOT NULL
request_hash text NOT NULL
decided_by uuid [FK → users.id] NULL
decided_at timestamp with time zone NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
```

Constraints:

- `production_substitutions_idempotency_key_key`: UNIQUE (idempotency_key)
- `production_substitutions_decided_by_fkey`: FOREIGN KEY (decided_by) REFERENCES users(id) ON DELETE SET NULL
- `production_substitutions_production_allocation_id_fkey`: FOREIGN KEY (production_allocation_id) REFERENCES production_allocations(id) ON DELETE RESTRICT
- `production_substitutions_replacement_variant_id_fkey`: FOREIGN KEY (replacement_variant_id) REFERENCES product_variants(id) ON DELETE RESTRICT
- `production_substitutions_decision_check`: CHECK ((decision = ANY (ARRAY['pending'::text, 'accepted'::text, 'wait_replacement'::text, 'cancelled'::text, 'expired'::text])))
- `production_substitutions_quantity_check`: CHECK ((quantity > 0))

---

### `products`

```text
id uuid [PK] NOT NULL
category_id uuid [FK → categories.id] NOT NULL
name text NOT NULL
slug text [UK] NOT NULL
description text NULL
base_price integer NOT NULL
status text NOT NULL DEFAULT 'draft'::text
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
is_featured boolean NOT NULL DEFAULT false
product_code text NULL
short_description text NULL
long_description text NULL
selling_mode text NOT NULL DEFAULT 'unavailable'::text
```

Constraints:

- `products_slug_key`: UNIQUE (slug)
- `products_category_id_fkey`: FOREIGN KEY (category_id) REFERENCES categories(id)
- `products_base_price_check`: CHECK ((base_price >= 0))
- `products_selling_mode_check`: CHECK ((selling_mode = ANY (ARRAY['ready_stock'::text, 'preorder'::text, 'unavailable'::text])))

Indexes:

- `idx_products_active_featured_created_at`: CREATE INDEX idx_products_active_featured_created_at ON public.products USING btree (is_featured, created_at DESC) WHERE (status = 'active'::text)
- `idx_products_category_id`: CREATE INDEX idx_products_category_id ON public.products USING btree (category_id)
- `idx_products_product_code`: CREATE UNIQUE INDEX idx_products_product_code ON public.products USING btree (product_code) WHERE (product_code IS NOT NULL)
- `idx_products_slug`: CREATE INDEX idx_products_slug ON public.products USING btree (slug)
- `idx_products_status`: CREATE INDEX idx_products_status ON public.products USING btree (status)

---

### `refund_obligations`

```text
id uuid [PK] NOT NULL
order_id uuid [FK → orders.id] NOT NULL
source_type text NOT NULL
source_id uuid NOT NULL
amount integer NOT NULL
settled_amount integer NOT NULL DEFAULT 0
status text NOT NULL
reason text NOT NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
```

Constraints:

- `refund_obligations_source_type_source_id_key`: UNIQUE (source_type, source_id)
- `refund_obligations_order_id_fkey`: FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE RESTRICT
- `refund_obligations_amount_check`: CHECK ((amount > 0))
- `refund_obligations_check`: CHECK (((settled_amount >= 0) AND (settled_amount <= amount)))
- `refund_obligations_status_check`: CHECK ((status = ANY (ARRAY['due'::text, 'partially_settled'::text, 'settled'::text, 'waived'::text])))

Indexes:

- `idx_refund_obligations_status`: CREATE INDEX idx_refund_obligations_status ON public.refund_obligations USING btree (status, created_at)

---

### `return_items`

```text
id uuid [PK] NOT NULL
return_id uuid [FK → returns.id] NOT NULL
order_item_id uuid [FK → order_items.id] NOT NULL
quantity integer NOT NULL
disposition text NULL
refund_amount integer NOT NULL DEFAULT 0
```

Constraints:

- `return_items_return_id_order_item_id_key`: UNIQUE (return_id, order_item_id)
- `return_items_order_item_id_fkey`: FOREIGN KEY (order_item_id) REFERENCES order_items(id) ON DELETE RESTRICT
- `return_items_return_id_fkey`: FOREIGN KEY (return_id) REFERENCES returns(id) ON DELETE RESTRICT
- `return_items_disposition_check`: CHECK ((disposition = ANY (ARRAY['sellable'::text, 'damaged'::text, 'rejected'::text])))
- `return_items_quantity_check`: CHECK ((quantity > 0))
- `return_items_refund_amount_check`: CHECK ((refund_amount >= 0))

---

### `returns`

```text
id uuid [PK] NOT NULL
order_id uuid [FK → orders.id] NOT NULL
status text NOT NULL
actor_type text NOT NULL
actor_id uuid NULL
reason text NULL
idempotency_key text [UK] NOT NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
request_hash text NOT NULL DEFAULT ''::text
replacement_order_id uuid [UK, FK → orders.id] NULL
```

Constraints:

- `returns_idempotency_key_key`: UNIQUE (idempotency_key)
- `returns_replacement_order_id_key`: UNIQUE (replacement_order_id)
- `returns_order_id_fkey`: FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE RESTRICT
- `returns_replacement_order_id_fkey`: FOREIGN KEY (replacement_order_id) REFERENCES orders(id) ON DELETE RESTRICT
- `returns_actor_type_check`: CHECK ((actor_type = ANY (ARRAY['customer'::text, 'admin'::text, 'system'::text, 'courier'::text])))
- `returns_status_check`: CHECK ((status = ANY (ARRAY['requested'::text, 'received'::text, 'inspected'::text, 'rejected'::text])))

---

### `service_reviews`

```text
id uuid [PK] NOT NULL
customer_id uuid [UK, FK → customers.id] NOT NULL
customer_name text NOT NULL
location text NULL
rating integer NOT NULL
comment text NOT NULL
status text NOT NULL DEFAULT 'pending'::text
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
```

Constraints:

- `service_reviews_customer_id_key`: UNIQUE (customer_id)
- `service_reviews_customer_id_fkey`: FOREIGN KEY (customer_id) REFERENCES customers(id) ON DELETE CASCADE
- `service_reviews_rating_check`: CHECK (((rating >= 1) AND (rating <= 5)))

Indexes:

- `idx_service_reviews_created_at`: CREATE INDEX idx_service_reviews_created_at ON public.service_reviews USING btree (created_at)
- `idx_service_reviews_customer_id`: CREATE INDEX idx_service_reviews_customer_id ON public.service_reviews USING btree (customer_id)
- `idx_service_reviews_status`: CREATE INDEX idx_service_reviews_status ON public.service_reviews USING btree (status)

---

### `stock_reservations`

```text
id uuid [PK] NOT NULL
order_item_id uuid [UK, FK → order_items.id] NOT NULL
variant_id uuid [FK → product_variants.id] NOT NULL
location_id uuid [FK → inventory_locations.id] NOT NULL
quantity integer NOT NULL
state text NOT NULL
idempotency_key text [UK] NOT NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
released_at timestamp with time zone NULL
consumed_at timestamp with time zone NULL
```

Constraints:

- `stock_reservations_idempotency_key_key`: UNIQUE (idempotency_key)
- `stock_reservations_order_item_id_key`: UNIQUE (order_item_id)
- `stock_reservations_location_id_fkey`: FOREIGN KEY (location_id) REFERENCES inventory_locations(id) ON DELETE RESTRICT
- `stock_reservations_order_item_id_fkey`: FOREIGN KEY (order_item_id) REFERENCES order_items(id) ON DELETE RESTRICT
- `stock_reservations_variant_id_fkey`: FOREIGN KEY (variant_id) REFERENCES product_variants(id) ON DELETE RESTRICT
- `stock_reservations_quantity_check`: CHECK ((quantity > 0))
- `stock_reservations_state_check`: CHECK ((state = ANY (ARRAY['active'::text, 'released'::text, 'consumed'::text])))

---

### `users`

```text
id uuid [PK] NOT NULL
name text NOT NULL
email text [UK] NOT NULL
password_hash text NOT NULL
role text NOT NULL
status text NOT NULL DEFAULT 'active'::text
last_login_at timestamp with time zone NULL
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
auth_version bigint NOT NULL DEFAULT 1
```

Constraints:

- `users_email_key`: UNIQUE (email)
- `users_auth_version_check`: CHECK ((auth_version > 0))

Indexes:

- `idx_users_role`: CREATE INDEX idx_users_role ON public.users USING btree (role)
- `idx_users_status`: CREATE INDEX idx_users_status ON public.users USING btree (status)

---

### `variant_option_values`

```text
variant_id uuid [PK, FK → product_variants.id] NOT NULL
option_value_id uuid [PK, FK → product_option_values.id] NOT NULL
```

Constraints:

- `variant_option_values_option_value_id_fkey`: FOREIGN KEY (option_value_id) REFERENCES product_option_values(id) ON DELETE RESTRICT
- `variant_option_values_variant_id_fkey`: FOREIGN KEY (variant_id) REFERENCES product_variants(id) ON DELETE RESTRICT

---

### `vendors`

```text
id uuid [PK] NOT NULL
code text [UK] NOT NULL
name text NOT NULL
contact_name text NULL
phone text NULL
email text NULL
notes text NULL
active boolean NOT NULL DEFAULT true
created_at timestamp with time zone NOT NULL DEFAULT now()
updated_at timestamp with time zone NOT NULL DEFAULT now()
```

Constraints:

- `vendors_code_key`: UNIQUE (code)
