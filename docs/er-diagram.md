# TrendMerch Database Entity-Relationship (ER) Diagram

This document contains the Entity-Relationship (ER) diagrams for the TrendMerch platform, mapping the PostgreSQL schema described in [database-schema.md](file:///home/prosh/projects/trendmerch-api/docs/database-schema.md).

The schema consists of **24 tables** optimized for ready-stock items, preorder drops, custom request quote workflows, production tracking, and operational logging.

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
        timestamptz last_login_at
        timestamptz created_at
        timestamptz updated_at
    }

    categories {
        uuid id PK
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

    product_variants {
        uuid id PK
        uuid product_id FK
        text sku
        text tshirt_type
        text size
        text color_name
        text color_hex
        int price_override
        int stock_quantity
        int reserved_quantity
        boolean active
        timestamptz created_at
        timestamptz updated_at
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
        text method
        text payment_type
        text status
        int amount
        text sender_number_raw
        text sender_number_normalized
        text transaction_id
        text screenshot_url
        text gateway_reference
        uuid verified_by_user_id FK
        timestamptz verified_at
        text rejected_reason
        text notes
        timestamptz created_at
        timestamptz updated_at
    }

    deliveries {
        uuid id PK
        uuid order_id FK
        text zone
        text courier_partner
        text courier_order_id
        text tracking_id
        int delivery_charge_collected
        int courier_cost
        int cod_amount
        text cod_status
        timestamptz cod_collected_at
        timestamptz cod_payout_received_at
        int courier_fee
        int cod_fee
        int net_payout
        text status
        text failed_reason
        int redelivery_count
        timestamptz pickup_at
        timestamptz shipped_at
        timestamptz delivered_at
        timestamptz returned_at
        text notes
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

    inventory_movements {
        uuid id PK
        uuid variant_id FK
        text movement_type
        int quantity_delta
        text reference_type
        uuid reference_id
        text notes
        uuid created_by_user_id FK
        timestamptz created_at
    }

    users ||--o{ product_designs : "creates"
    users ||--o{ product_designs : "approves"
    users ||--o{ payments : "verifies"
    users ||--o{ custom_requests : "assigned to"
    users ||--o{ bulk_requests : "assigned to"
    users ||--o{ production_batches : "creates"
    users ||--o{ status_history : "records change"
    users ||--o{ audit_logs : "performs"
    users ||--o{ social_leads : "assigned to"
    users ||--o{ reply_templates : "manages"
    users ||--o{ inventory_movements : "logs movement"

    categories ||--o{ products : "contains"
    size_charts ||--o{ products : "defines sizes"
    product_designs ||--o{ products : "visualizes"
    
    products ||--o{ product_images : "has"
    products ||--o{ product_variants : "has"
    products ||--o{ drop_products : "included in"
    products ||--o{ order_items : "referenced in"
    products ||--o{ production_batch_items : "referenced in"
    products ||--o{ social_leads : "interested in"

    product_variants ||--o{ order_items : "referenced in"
    product_variants ||--o{ production_batch_items : "referenced in"
    product_variants ||--o{ inventory_movements : "tracks stock"

    drops ||--o{ drop_products : "contains"
    drops ||--o{ order_items : "associated drop"
    drops ||--o{ production_batches : "for drop"
    drops ||--o{ social_leads : "interested in"

    customers ||--o{ orders : "places"
    customers ||--o{ custom_requests : "submits"

    orders ||--|{ order_items : "contains"
    orders ||--o{ payments : "paid by"
    orders ||--|| deliveries : "delivered via"
    orders ||--o{ custom_requests : "converted from"
    orders ||--o{ bulk_requests : "converted from"
    orders ||--o{ social_leads : "leads to"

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
This sub-domain governs how physical products and conceptual designs are categorized and represented.

- **`categories`** organizes products.
- **`size_charts`** defines sizing structures for different fit styles (regular, oversized, drop shoulder).
- **`product_designs`** registers conceptual ideas/mockups before they go live, tracking approval flow by administrators.
- **`products`** combines categories, size charts, and approved designs into a sellable catalog item.
- **`product_images`** holds multiple mockups or lifestyle views with a constraint allowing only one primary image per product.
- **`product_variants`** stores specific options (size, color, stock levels).

```mermaid
erDiagram
    categories ||--o{ products : "contains"
    size_charts ||--o{ products : "defines sizes"
    product_designs ||--o{ products : "visualizes"
    products ||--o{ product_images : "has"
    products ||--o{ product_variants : "has"
    users ||--o{ product_designs : "creates"
    users ||--o{ product_designs : "approves"

    categories {
        uuid id PK
        text name
        text slug
    }
    size_charts {
        uuid id PK
        text tshirt_type
        jsonb chart_data
    }
    product_designs {
        uuid id PK
        text title
        uuid created_by_user_id
        uuid approved_by_user_id
    }
    products {
        uuid id PK
        uuid category_id FK
        uuid design_id FK
        uuid size_chart_id FK
        text name
        int base_price
    }
    product_images {
        uuid id PK
        uuid product_id FK
        text url
        boolean is_primary
    }
    product_variants {
        uuid id PK
        uuid product_id FK
        text size
        text color_name
        int stock_quantity
    }
    users {
        uuid id PK
        text name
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
This is the core e-commerce transactional database that tracks orders, payments, and shipments.

- **`customers`** is phone-normalized to track repeat customers easily (without requiring account registration for checkout).
- **`orders`** stores the invoice details, UTM attribution data, totals, and current statuses.
- **`order_items`** contains snapshots of the variant's properties (to prevent changes to the live product catalog from invalidating historical order reports).
- **`payments`** handles manual payments (e.g. bKash/Nagad transactions) verified by staff, cash-on-delivery collection, and refunds.
- **`deliveries`** tracks courier zone pricing, shipping costs, and tracking details. It is a **1-to-1** relation with `orders`.

```mermaid
erDiagram
    customers ||--o{ orders : "places"
    orders ||--|{ order_items : "contains"
    orders ||--o{ payments : "paid by"
    orders ||--|| deliveries : "delivered via"
    users ||--o{ payments : "verifies"
    products ||--o{ order_items : "referenced in"
    product_variants ||--o{ order_items : "referenced in"
    drops ||--o{ order_items : "associated drop"

    customers {
        uuid id PK
        text phone_normalized
    }
    orders {
        uuid id PK
        text order_number
        uuid customer_id FK
        int total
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
        text method
        text transaction_id
        uuid verified_by_user_id FK
    }
    deliveries {
        uuid id PK
        uuid order_id FK
        text courier_partner
        text tracking_id
    }
    users {
        uuid id PK
        text name
    }
    products { uuid id PK }
    product_variants { uuid id PK }
    drops { uuid id PK }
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
| `products` | `categories` | `category_id` | N:1 | Every product belongs to one category. |
| `products` | `size_charts` | `size_chart_id` | N:1 | Products optional size standard definitions. |
| `products` | `product_designs` | `design_id` | N:1 | A product displays a registered theme design. |
| `product_images` | `products` | `product_id` | N:1 (with unique constraint) | Gallery entries; only one can be set primary. |
| `product_variants` | `products` | `product_id` | N:1 | Standard variant options (size, color options). |
| `drop_products` | `drops` | `drop_id` | N:1 | Campaign aggregation. |
| `drop_products` | `products` | `product_id` | N:1 | Standard product inclusion. |
| `orders` | `customers` | `customer_id` | N:1 | Invoice billing entity. |
| `order_items` | `orders` | `order_id` | N:1 (Cascade delete) | Invoice detail items. |
| `payments` | `orders` | `order_id` | N:1 | Multiple partial manual transactions. |
| `deliveries` | `orders` | `order_id` | 1:1 | One unique courier delivery parcel status. |
| `production_batches` | `drops` | `drop_id` | N:1 | Drop production execution. |
| `production_batches` | `vendors` | `vendor_id` | N:1 | Contract manufacturer batching. |
| `production_batch_items` | `production_batches` | `production_batch_id`| N:1 | Batch lines. |
| `order_items` | `production_batches` | `production_batch_id`| N:1 | Fulfillable production lot details. |
| `inventory_movements` | `product_variants` | `variant_id` | N:1 | Historical audit ledger for ready stock. |
