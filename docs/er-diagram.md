# TrendMerch Database Entity-Relationship (ER) Diagram

This document maps the PostgreSQL schema described in [database-schema.md](database-schema.md). Domain language lives in [CONTEXT.md](../CONTEXT.md); ready-stock rules in [ready-stock-lifecycle.md](specs/ready-stock-lifecycle.md).

The live foundation covers hierarchical catalog options, inventory ledgers, ready-stock order/delivery/payment lifecycles, returns, and admin permissions, plus planned tables for drops, production, and social ops.

---

## 1. Full Database ER Diagram

The diagram below represents the complete system and all relations. Hover over nodes to highlight connections, or refer to the Sub-Domain diagrams in Section 2 for isolated views.

```mermaid
erDiagram
    users {
        uuid id PK
        text name
        text email
        text phone
        text password_hash
        text role
        text status
        bigint auth_version
        timestamptz last_login_at
        timestamptz created_at
        timestamptz updated_at
    }

    categories {
        uuid id PK
        uuid parent_category_id FK
        text name
        text slug
        text description
        int sort_order
        text status
        timestamptz created_at
        timestamptz updated_at
        timestamptz deleted_at
    }

    size_charts {
        uuid id PK
        text name
        text tshirt_type
        jsonb chart_data
        text unit
        text notes
        boolean active
        timestamptz created_at
        timestamptz updated_at
    }

    product_designs {
        uuid id PK
        text title
        text slug
        text design_type
        text source_trend
        text brief
        text risk_level
        text risk_notes
        text artwork_url
        text mockup_url
        text status
        uuid created_by_user_id FK
        uuid approved_by_user_id FK
        timestamptz approved_at
        timestamptz created_at
        timestamptz updated_at
    }

    products {
        uuid id PK
        uuid category_id FK
        uuid design_id FK
        uuid size_chart_id FK
        text name
        text slug
        text product_code
        text description_short
        text description_long
        text product_kind
        text default_fulfillment_type
        text status
        int base_price
        int compare_at_price
        text fabric_type
        int gsm
        text print_method
        text care_instructions
        boolean is_featured
        timestamptz created_at
        timestamptz updated_at
        timestamptz deleted_at
    }

    product_images {
        uuid id PK
        uuid product_id FK
        text object_key
        text url
        text alt_text
        text image_type
        int sort_order
        boolean is_primary
        timestamptz created_at
        timestamptz updated_at
    }

    product_options {
        uuid id PK
        uuid product_id FK
        text name
        text presentation_type
        int sort_order
        boolean active
    }

    product_option_values {
        uuid id PK
        uuid product_option_id FK
        text label
        text swatch_hex
        text image_url
        int sort_order
        boolean active
    }

    variant_option_values {
        uuid variant_id PK_FK
        uuid option_value_id PK_FK
    }

    product_variants {
        uuid id PK
        uuid product_id FK
        text sku
        text combination_key
        text tshirt_type
        text size
        text color_name
        text color_hex
        int price_override
        boolean active
        timestamptz created_at
        timestamptz updated_at
    }

    inventory_locations {
        uuid id PK
        text code
        text name
        boolean active
    }

    inventory_balances {
        uuid variant_id PK_FK
        uuid location_id PK_FK
        int on_hand_quantity
        int reserved_quantity
        timestamptz updated_at
    }

    inventory_movements {
        uuid id PK
        uuid variant_id FK
        uuid location_id FK
        int quantity_delta
        text reason
        text note
        text source_type
        uuid source_id
        text actor_type
        uuid actor_id
        text idempotency_key
        timestamptz created_at
    }

    stock_reservations {
        uuid id PK
        uuid order_item_id FK
        uuid variant_id FK
        uuid location_id FK
        int quantity
        text state
        text idempotency_key
    }

    admin_permissions {
        uuid user_id PK_FK
        text permission PK
        timestamptz created_at
    }

    returns {
        uuid id PK
        uuid order_id FK
        text status
        uuid replacement_order_id FK
        text idempotency_key
    }

    return_items {
        uuid id PK
        uuid return_id FK
        uuid order_item_id FK
        int quantity
        text disposition
        int refund_amount
    }

    outbox_events {
        uuid id PK
        text event_type
        text aggregate_type
        uuid aggregate_id
        jsonb payload
        timestamptz occurred_at
        timestamptz processed_at
    }

    drops {
        uuid id PK
        text code
        text name
        text slug
        text theme
        text description
        text status
        timestamptz starts_at
        timestamptz closes_at
        date estimated_production_start
        date estimated_delivery_start
        date estimated_delivery_end
        text payment_rule
        int advance_amount
        int minimum_order_threshold
        text social_post_url
        timestamptz created_at
        timestamptz updated_at
    }

    drop_products {
        uuid id PK
        uuid drop_id FK
        uuid product_id FK
        int sort_order
        boolean featured
        int drop_price
        timestamptz created_at
    }

    customers {
        uuid id PK
        text name
        text phone_raw
        text phone_normalized
        text email
        text default_district
        text default_area
        text default_address
        int failed_delivery_count
        int successful_order_count
        text notes
        timestamptz created_at
        timestamptz updated_at
    }

    orders {
        uuid id PK
        text order_number
        uuid customer_id FK
        text customer_name
        text customer_phone_raw
        text customer_phone_normalized
        text customer_email
        text delivery_address
        text district
        text area
        text source_platform
        text source_ref
        text utm_source
        text utm_medium
        text utm_campaign
        text order_type
        int subtotal
        int delivery_charge
        int discount
        int total
        int advance_required
        int amount_due
        text payment_plan
        text primary_payment_method
        text remaining_payment_method
        text payment_status
        text order_status
        text delivery_status
        text notes_customer
        text notes_admin
        timestamptz confirmed_at
        timestamptz cancelled_at
        timestamptz completed_at
        timestamptz created_at
        timestamptz updated_at
    }

    order_items {
        uuid id PK
        uuid order_id FK
        uuid product_id FK
        uuid variant_id FK
        uuid drop_id FK
        text product_name_snapshot
        text variant_label_snapshot
        text tshirt_type_snapshot
        text size_snapshot
        text color_snapshot
        int unit_price
        int quantity
        int line_total
        text fulfillment_type
        uuid production_batch_id FK
        timestamptz created_at
    }

    payments {
        uuid id PK
        uuid order_id FK
        uuid parent_payment_id FK
        text kind
        int amount
        text currency
        text method
        text status
        text external_reference
        text reason
        text actor_type
        uuid actor_id
        text idempotency_key
        text request_hash
        timestamptz created_at
        timestamptz updated_at
    }

    deliveries {
        uuid id PK
        uuid order_id FK
        text status
        text courier_provider
        text courier_reference
        timestamptz dispatched_at
        timestamptz delivered_at
        timestamptz returned_at
        timestamptz created_at
        timestamptz updated_at
    }

    custom_requests {
        uuid id PK
        text request_number
        uuid customer_id FK
        text customer_name
        text phone_raw
        text phone_normalized
        text email
        text tshirt_type
        text size
        text color
        int quantity
        text design_text
        text reference_file_url
        text description
        date deadline
        text delivery_location
        int budget
        text status
        int quote_amount
        int advance_required
        text proof_url
        uuid converted_order_id FK
        uuid assigned_user_id FK
        text notes_admin
        timestamptz created_at
        timestamptz updated_at
    }

    bulk_requests {
        uuid id PK
        text request_number
        text contact_name
        text organization_name
        text phone_raw
        text phone_normalized
        text email
        int quantity
        text tshirt_type
        jsonb size_breakdown
        text design_reference_url
        text description
        date deadline
        text delivery_location
        int budget
        text status
        int quote_amount
        int advance_required
        uuid converted_order_id FK
        uuid assigned_user_id FK
        text notes_admin
        timestamptz created_at
        timestamptz updated_at
    }

    vendors {
        uuid id PK
        text name
        text contact_person
        text phone
        text address
        jsonb capabilities
        int rating
        text status
        text notes
        timestamptz created_at
        timestamptz updated_at
    }

    production_batches {
        uuid id PK
        text batch_number
        uuid drop_id FK
        uuid vendor_id FK
        text source_type
        text status
        date expected_completion_date
        date actual_completion_date
        int total_quantity
        int total_cost
        text notes
        uuid created_by_user_id FK
        timestamptz created_at
        timestamptz updated_at
    }

    production_batch_items {
        uuid id PK
        uuid production_batch_id FK
        uuid product_id FK
        uuid variant_id FK
        text product_name_snapshot
        text tshirt_type_snapshot
        text size_snapshot
        text color_snapshot
        int quantity
        int unit_cost
        int total_cost
        int qc_passed_quantity
        int qc_failed_quantity
        text notes
        timestamptz created_at
    }

    status_history {
        uuid id PK
        text entity_type
        uuid entity_id
        text from_status
        text to_status
        text reason
        uuid changed_by_user_id FK
        timestamptz created_at
    }

    audit_logs {
        uuid id PK
        uuid user_id FK
        text action
        text entity_type
        uuid entity_id
        jsonb metadata
        timestamptz created_at
    }

    social_leads {
        uuid id PK
        text platform
        text post_url
        text customer_profile_url
        text customer_name
        text phone_raw
        text phone_normalized
        text message_text
        text intent
        uuid product_id FK
        uuid drop_id FK
        text status
        uuid converted_order_id FK
        uuid converted_custom_request_id FK
        uuid converted_bulk_request_id FK
        uuid assigned_user_id FK
        text notes
        timestamptz created_at
        timestamptz updated_at
    }

    reply_templates {
        uuid id PK
        text title
        text category
        text body
        text language_style
        boolean active
        uuid created_by_user_id FK
        timestamptz created_at
        timestamptz updated_at
    }

    customer_otps {
        uuid id PK
        text phone_normalized
        text otp_code
        timestamptz expires_at
        int attempts
        boolean verified
        timestamptz created_at
    }

    order_number_counters {
        date order_date PK
        bigint last_value
    }

    product_reviews {
        uuid id PK
        uuid product_id FK
        uuid customer_id FK
        text customer_name
        text location
        int rating
        text comment
        text status
        timestamptz created_at
        timestamptz updated_at
    }

    service_reviews {
        uuid id PK
        uuid customer_id FK
        text customer_name
        text location
        int rating
        text comment
        text status
        timestamptz created_at
        timestamptz updated_at
    }

    users ||--o{ product_designs : "creates"
    users ||--o{ product_designs : "approves"
    users ||--o{ custom_requests : "assigned to"
    users ||--o{ bulk_requests : "assigned to"
    users ||--o{ production_batches : "creates"
    users ||--o{ status_history : "records change"
    users ||--o{ audit_logs : "performs"
    users ||--o{ social_leads : "assigned to"
    users ||--o{ reply_templates : "manages"
    customers ||--o{ product_reviews : "writes"
    products ||--o{ product_reviews : "reviewed in"
    customers ||--o| service_reviews : "writes"

    categories ||--o{ categories : "parent of"
    categories ||--o{ products : "contains"
    size_charts ||--o{ products : "defines sizes"
    product_designs ||--o{ products : "visualizes"
    
    products ||--o{ product_images : "has"
    products ||--o{ product_options : "defines"
    products ||--o{ product_variants : "has"
    products ||--o{ drop_products : "included in"
    products ||--o{ order_items : "referenced in"
    products ||--o{ production_batch_items : "referenced in"
    products ||--o{ social_leads : "interested in"

    product_options ||--o{ product_option_values : "allows"
    product_option_values ||--o{ variant_option_values : "used in"
    product_variants ||--o{ variant_option_values : "composed of"
    product_variants ||--o{ order_items : "referenced in"
    product_variants ||--o{ production_batch_items : "referenced in"
    product_variants ||--o{ inventory_balances : "stock at"
    product_variants ||--o{ inventory_movements : "movement of"
    product_variants ||--o{ stock_reservations : "reserved as"
    inventory_locations ||--o{ inventory_balances : "holds"
    inventory_locations ||--o{ inventory_movements : "at"
    inventory_locations ||--o{ stock_reservations : "at"

    drops ||--o{ drop_products : "contains"
    drops ||--o{ order_items : "associated drop"
    drops ||--o{ production_batches : "for drop"
    drops ||--o{ social_leads : "interested in"

    customers ||--o{ orders : "places"
    customers ||--o{ custom_requests : "submits"

    users ||--o{ admin_permissions : "granted"

    orders ||--|{ order_items : "contains"
    orders ||--o{ payments : "paid by"
    orders ||--|| deliveries : "delivered via"
    orders ||--o{ returns : "may return"
    orders ||--o{ custom_requests : "converted from"
    orders ||--o{ bulk_requests : "converted from"
    orders ||--o{ social_leads : "leads to"
    order_items ||--o| stock_reservations : "reserves"
    returns ||--|{ return_items : "contains"
    returns ||--o| orders : "exchange replacement"
    return_items }o--|| order_items : "from"

    vendors ||--o{ production_batches : "manufactures"
    
    production_batches ||--o{ production_batch_items : "contains"
    production_batches ||--o{ order_items : "fulfills"

    custom_requests ||--o{ social_leads : "leads to"
    bulk_requests ||--o{ social_leads : "leads to"
```

---

## 2. Sub-Domain ER Diagrams

To prevent clutter, the schema is decomposed into logical sub-domains below.

### 2.1. Product Catalog & Designs

- **`categories`** form a tree (`parent_category_id`); slugs are globally unique.
- **`size_charts`** / **`product_designs`** remain optional product attachments.
- **`products`** have immutable `product_code` and poisha `base_price`.
- **`product_options` / `product_option_values`** define axes; variants are Cartesian combinations.
- **`product_variants`** hold SKU, `combination_key`, price override, and active flag — not inventory source of truth.
- **`product_images`** allow at most one primary image per product.

```mermaid
erDiagram
    categories ||--o{ categories : "parent of"
    categories ||--o{ products : "contains"
    size_charts ||--o{ products : "defines sizes"
    product_designs ||--o{ products : "visualizes"
    products ||--o{ product_images : "has"
    products ||--o{ product_options : "defines"
    products ||--o{ product_variants : "has"
    product_options ||--o{ product_option_values : "allows"
    product_option_values ||--o{ variant_option_values : "used in"
    product_variants ||--o{ variant_option_values : "composed of"
    users ||--o{ product_designs : "creates"
    users ||--o{ product_designs : "approves"

    categories {
        uuid id PK
        uuid parent_category_id FK
        text name
        text slug
        text status
    }
    products {
        uuid id PK
        uuid category_id FK
        text name
        text product_code
        int base_price
        text status
    }
    product_options {
        uuid id PK
        uuid product_id FK
        text name
        text presentation_type
    }
    product_option_values {
        uuid id PK
        uuid product_option_id FK
        text label
    }
    product_variants {
        uuid id PK
        uuid product_id FK
        text sku
        text combination_key
        int price_override
        boolean active
    }
    product_images {
        uuid id PK
        uuid product_id FK
        boolean is_primary
    }
```

---

### 2.1b. Inventory Ledgers

- **`inventory_locations`** — default `main` seeded; all rows location-aware.
- **`inventory_balances`** — cached on-hand and reserved per variant/location.
- **`inventory_movements`** — immutable on-hand deltas.
- **`stock_reservations`** — one active reservation per confirmed stock order item.

```mermaid
erDiagram
    inventory_locations ||--o{ inventory_balances : "holds"
    inventory_locations ||--o{ inventory_movements : "at"
    inventory_locations ||--o{ stock_reservations : "at"
    product_variants ||--o{ inventory_balances : "stock at"
    product_variants ||--o{ inventory_movements : "movement of"
    product_variants ||--o{ stock_reservations : "reserved as"
    order_items ||--o| stock_reservations : "reserves"

    inventory_locations {
        uuid id PK
        text code
        text name
    }
    inventory_balances {
        uuid variant_id PK_FK
        uuid location_id PK_FK
        int on_hand_quantity
        int reserved_quantity
    }
    inventory_movements {
        uuid id PK
        uuid variant_id FK
        uuid location_id FK
        int quantity_delta
        text reason
        text idempotency_key
    }
    stock_reservations {
        uuid id PK
        uuid order_item_id FK
        uuid variant_id FK
        int quantity
        text state
    }
    product_variants {
        uuid id PK
        text sku
    }
    order_items {
        uuid id PK
        uuid order_id FK
        uuid variant_id FK
    }
```

---

### 2.2. Preorder Drops & Campaigns
TrendMerch is a drop-centric platform. This subdomain manages the life-cycle of preorder campaigns.

- **`drops`** manages drop parameters (dates, goals, social links, advance rules).
- **`drop_products`** resolves the many-to-many relationship between `drops` and `products` to identify what merchandise is available in which campaign.

```mermaid
erDiagram
    drops ||--o{ drop_products : "contains"
    products ||--o{ drop_products : "included in"

    drops {
        uuid id PK
        text code
        text name
        timestamptz starts_at
        timestamptz closes_at
    }
    products {
        uuid id PK
        text name
    }
    drop_products {
        uuid id PK
        uuid drop_id FK
        uuid product_id FK
        int drop_price
    }
```

---

### 2.3. Transactions, Customers & Fulfillment

- **`customers`** are phone-normalized; storefront checkout requires OTP auth.
- **`orders`** hold commercial state, poisha totals, and `rounding_adjustment`.
- **`order_items`** snapshot product/variant labels and unit prices at order time.
- **`payments`** ledger rows (`kind` payment/refund) are the money source of truth; order payment fields are projections.
- **`deliveries`** are 1:1 provider-neutral ready-stock records (`ready` → `dispatched` → `delivered` / `returned`).
- **`returns` / `return_items`** handle post-dispatch goods; only sellable units return to stock.

```mermaid
erDiagram
    customers ||--o{ orders : "places"
    orders ||--|{ order_items : "contains"
    orders ||--o{ payments : "paid by"
    orders ||--|| deliveries : "delivered via"
    orders ||--o{ returns : "may return"
    returns ||--|{ return_items : "contains"
    return_items }o--|| order_items : "from"
    payments ||--o{ payments : "parent refund of"
    products ||--o{ order_items : "referenced in"
    product_variants ||--o{ order_items : "referenced in"
    drops ||--o{ order_items : "associated drop"
    customers ||--o{ product_reviews : "writes"
    products ||--o{ product_reviews : "reviewed in"
    customers ||--o| service_reviews : "writes"

    customers {
        uuid id PK
        text phone_normalized
    }
    orders {
        uuid id PK
        text order_number
        uuid customer_id FK
        int total
        int rounding_adjustment
        text order_status
        text payment_status
    }
    order_items {
        uuid id PK
        uuid order_id FK
        uuid product_id FK
        uuid variant_id FK
        uuid drop_id FK
        text product_name_snapshot
        int quantity
    }
    payments {
        uuid id PK
        uuid order_id FK
        uuid parent_payment_id FK
        text kind
        int amount
        text method
        text status
        text idempotency_key
    }
    deliveries {
        uuid id PK
        uuid order_id FK
        text status
    }
    returns {
        uuid id PK
        uuid order_id FK
        text status
        uuid replacement_order_id FK
    }
    return_items {
        uuid id PK
        uuid return_id FK
        uuid order_item_id FK
        int quantity
        text disposition
        int refund_amount
    }
    users {
        uuid id PK
        text name
    }
    products { uuid id PK }
    product_variants { uuid id PK }
    drops { uuid id PK }
    customer_otps {
        uuid id PK
        text phone_normalized
        text otp_code
        timestamptz expires_at
    }
    order_number_counters {
        date order_date PK
        bigint last_value
    }
    product_reviews {
        uuid id PK
        uuid product_id FK
        uuid customer_id FK
        text customer_name
        int rating
        text comment
        text status
    }
    service_reviews {
        uuid id PK
        uuid customer_id FK
        text customer_name
        int rating
        text comment
        text status
    }
```

---

### 2.4. Production & Supply Chain
For drops or preorders, production needs to be batched and tracked with external vendors.

- **`vendors`** contains manufacturing companies and their rating/capabilities.
- **`production_batches`** aggregates bulk production runs assigned to vendors. It references `drops` to cluster preorder items.
- **`production_batch_items`** stores the breakdown of variant quantities sent to production.
- **`order_items`** link directly to `production_batches` once fulfillment processes start.

```mermaid
erDiagram
    vendors ||--o{ production_batches : "manufactures"
    drops ||--o{ production_batches : "for drop"
    production_batches ||--o{ production_batch_items : "contains"
    products ||--o{ production_batch_items : "referenced in"
    product_variants ||--o{ production_batch_items : "referenced in"
    production_batches ||--o{ order_items : "fulfills"
    users ||--o{ production_batches : "manages"

    vendors {
        uuid id PK
        text name
    }
    production_batches {
        uuid id PK
        text batch_number
        uuid drop_id FK
        uuid vendor_id FK
        uuid created_by_user_id FK
    }
    production_batch_items {
        uuid id PK
        uuid production_batch_id FK
        uuid product_id FK
        uuid variant_id FK
        int quantity
    }
    order_items {
        uuid id PK
        uuid production_batch_id FK
    }
    users { uuid id PK }
    drops { uuid id PK }
    products { uuid id PK }
    product_variants { uuid id PK }
```

---

### 2.5. Social Leads & Custom requests (CRM)
Tracks user custom requests, bulk quotes, and social media leads before converting them to official customer orders.

- **`social_leads`** logs customer profile URLs and expressions of interest in specific products or drops.
- **`custom_requests`** records details of custom/one-off designs.
- **`bulk_requests`** records event/group design proposals and size breakdowns.

```mermaid
erDiagram
    customers ||--o{ custom_requests : "submits"
    orders ||--o{ custom_requests : "converted from"
    orders ||--o{ bulk_requests : "converted from"
    custom_requests ||--o{ social_leads : "leads to"
    bulk_requests ||--o{ social_leads : "leads to"
    orders ||--o{ social_leads : "leads to"
    products ||--o{ social_leads : "interested in"
    drops ||--o{ social_leads : "interested in"
    users ||--o{ social_leads : "assigned to"
    users ||--o{ custom_requests : "assigned to"
    users ||--o{ bulk_requests : "assigned to"

    customers { uuid id PK }
    orders { uuid id PK }
    products { uuid id PK }
    drops { uuid id PK }
    users { uuid id PK }
    social_leads {
        uuid id PK
        text platform
        uuid converted_order_id FK
        uuid converted_custom_request_id FK
        uuid converted_bulk_request_id FK
    }
    custom_requests {
        uuid id PK
        uuid customer_id FK
        uuid converted_order_id FK
    }
    bulk_requests {
        uuid id PK
        uuid converted_order_id FK
    }
```

---

## 3. Reference Summary of Relationships

| Child Table | Parent Table | Column (FK) | Relation Type | Description |
| :--- | :--- | :--- | :--- | :--- |
| `categories` | `categories` | `parent_category_id` | N:1 | Hierarchical taxonomy. |
| `products` | `categories` | `category_id` | N:1 | One direct category per product. |
| `products` | `size_charts` | `size_chart_id` | N:1 | Optional size chart. |
| `products` | `product_designs` | `design_id` | N:1 | Optional design attachment. |
| `product_images` | `products` | `product_id` | N:1 | Gallery; unique primary per product. |
| `product_options` | `products` | `product_id` | N:1 | Product-owned option axes. |
| `product_option_values` | `product_options` | `product_option_id` | N:1 | Allowed values on an axis. |
| `variant_option_values` | `product_variants` / `product_option_values` | composite | N:N | Variant composition. |
| `product_variants` | `products` | `product_id` | N:1 | Sellable SKU identity. |
| `inventory_balances` | `product_variants` / `inventory_locations` | composite PK | N:1 each | Cached on-hand/reserved. |
| `inventory_movements` | `product_variants` | `variant_id` | N:1 | Immutable on-hand ledger. |
| `stock_reservations` | `order_items` | `order_item_id` | 1:1 | Confirmed stock hold. |
| `drop_products` | `drops` / `products` | FKs | N:1 each | Campaign catalog. |
| `orders` | `customers` | `customer_id` | N:1 | Buyer identity. |
| `order_items` | `orders` | `order_id` | N:1 | Line items with snapshots. |
| `payments` | `orders` | `order_id` | N:1 | Money ledger rows. |
| `payments` | `payments` | `parent_payment_id` | N:1 | Refund → original payment. |
| `deliveries` | `orders` | `order_id` | 1:1 | Provider-neutral delivery state. |
| `returns` | `orders` | `order_id` | N:1 | Post-dispatch return header. |
| `return_items` | `returns` / `order_items` | FKs | N:1 each | Returned quantities. |
| `product_reviews` | `products` | `product_id` | N:1 | Customer review for product. |
| `product_reviews` | `customers` | `customer_id` | N:1 | Reviewer customer identity. |
| `service_reviews` | `customers` | `customer_id` | 1:1 | Reviewer customer identity (one per customer). |
| `admin_permissions` | `users` | `user_id` | N:1 | Named admin capabilities. |
| `production_batches` | `drops` / `vendors` | FKs | N:1 | Planned production. |
| `order_items` | `production_batches` | `production_batch_id` | N:1 | Optional production link. |
