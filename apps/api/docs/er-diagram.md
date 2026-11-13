# Database Entity-Relationship Diagram

This ERD is a partial visual map of the implemented PostgreSQL schema represented by the active files in `db/migrations/`. It intentionally excludes proposed entities that have no migration; use the database schema document for the complete current table inventory.

> Column details, defaults, checks, complete unique constraints, and indexes: [database schema](database-schema.md). The migrations remain authoritative.

```mermaid
erDiagram
    admin_permissions {
        uuid user_id FK, PK
        text permission PK
        timestamptz created_at
    }

    business_profiles {
        uuid id PK
        text trading_name
        text legal_name
        text address
        text phone
        text email
        text logo_url
        text currency
        text timezone
        text tax_identifier
        text trade_license_number
        boolean tax_invoice_enabled
        timestamptz created_at
        timestamptz updated_at
    }

    business_social_links {
        uuid id PK
        uuid business_profile_id FK
        text platform
        text url
        boolean enabled
        integer sort_order
    }

    storefront_announcements {
        uuid id PK
        text message
        boolean enabled
        integer sort_order
    }

    email_subscriptions {
        uuid id PK
        text email UK
        text status
        timestamptz consented_at
        timestamptz unsubscribed_at
    }

    email_subscription_events {
        uuid id PK
        uuid subscription_id FK
        text event_type
        uuid actor_id FK
        timestamptz occurred_at
    }

    support_requests {
        uuid id PK
        text reference_number UK
        uuid customer_id FK
        uuid order_id FK
        uuid assigned_user_id FK
        text status
        text priority
    }

    support_request_entries {
        uuid id PK
        uuid support_request_id FK
        uuid created_by FK
        text entry_type
        text body
    }

    categories {
        uuid id PK
        text name
        text slug UK
        text description
        integer sort_order
        text status
        timestamptz created_at
        timestamptz updated_at
        timestamptz deleted_at
        uuid parent_category_id FK
        text image_object_key
        text image_url
        text image_alt_text
    }

    coupon_drop_scopes {
        uuid coupon_id FK, PK
        uuid drop_id FK, PK
    }

    coupon_product_scopes {
        uuid coupon_id FK, PK
        uuid product_id FK, PK
    }

    coupon_redemptions {
        uuid id PK
        uuid coupon_id FK
        uuid order_id FK, UK
        uuid customer_id FK
        text code
        integer discount
        integer shipping_discount
        timestamptz created_at
    }

    coupons {
        uuid id PK
        text code UK
        text discount_type
        integer value
        integer max_discount
        integer minimum_subtotal
        timestamptz starts_at
        timestamptz ends_at
        integer usage_limit
        integer per_customer_limit
        boolean active
        timestamptz created_at
        timestamptz updated_at
        text_array eligible_order_types
        boolean reduces_required_advance
    }

    courier_events {
        uuid id PK
        text provider
        uuid delivery_id FK
        uuid order_id FK
        text consignment_id
        text merchant_order_id
        text event_name
        text provider_status
        timestamptz provider_timestamp
        jsonb payload
        integer collected_amount
        text invoice_id
        text return_reference
        text deduplication_hash UK
        text processing_state
        text processing_error
        timestamptz created_at
        timestamptz processed_at
        text reason
        text return_type
        integer delivery_fee
    }

    courier_tokens {
        text provider PK
        bytea encrypted_access_token
        bytea encrypted_refresh_token
        timestamptz expires_at
        timestamptz updated_at
    }

    customer_notices {
        uuid id PK
        uuid outbox_event_id FK
        uuid customer_id FK
        uuid order_id FK
        uuid drop_id FK
        text event_type
        text channel
        text destination
        jsonb payload
        text status
        integer attempt_count
        timestamptz next_attempt_at
        text last_error
        timestamptz delivered_at
        timestamptz created_at
        timestamptz updated_at
    }

    customer_auth_challenges {
        uuid id PK
        uuid customer_id FK
        uuid registration_id FK
        text destination_normalized
        text purpose
        bytea code_digest
        inet request_ip
        timestamptz expires_at
        integer attempts
        timestamptz consumed_at
        timestamptz created_at
    }

    customer_registrations {
        uuid id PK
        text name
        text email_normalized
        text phone_normalized
        text password_hash
        timestamptz expires_at
        timestamptz completed_at
    }

    customer_password_reset_sessions {
        uuid id PK
        uuid customer_id FK
        bytea token_digest UK
        timestamptz expires_at
        timestamptz consumed_at
    }

    customers {
        uuid id PK
        text name
        text phone_raw
        text phone_normalized UK
        text email
        text email_normalized UK
        text password_hash
        timestamptz email_verified_at
        timestamptz last_login_at
        text auth_status
        bigint auth_version
        text default_district
        text default_area
        text default_address
        integer failed_delivery_count
        integer successful_order_count
        text notes
        timestamptz created_at
        timestamptz updated_at
    }

    deliveries {
        uuid id PK
        uuid order_id FK, UK
        text status
        text provider
        text consignment_id
        timestamptz dispatched_at
        timestamptz delivered_at
        timestamptz returned_at
        timestamptz created_at
        timestamptz updated_at
        text booking_state
        text booking_idempotency_key
        text latest_provider_status
        bigint provider_store_id
        bigint provider_city_id
        bigint provider_zone_id
        bigint provider_area_id
        integer delivery_type
        integer shipment_weight_grams
        integer cod_amount
        integer quoted_courier_fee
        integer actual_courier_fee
        text special_instructions
        timestamptz booked_at
        timestamptz provider_updated_at
        boolean reconciliation_required
        text reconciliation_reason
    }

    delivery_attempts {
        uuid id PK
        uuid delivery_id FK
        uuid order_id FK
        integer attempt_number
        text status
        text failure_reason
        text idempotency_key UK
        text actor_type
        uuid actor_id
        timestamptz attempted_at
        timestamptz failed_at
        timestamptz succeeded_at
        timestamptz created_at
        timestamptz updated_at
    }

    drop_products {
        uuid id PK
        uuid drop_id FK
        uuid product_id FK
        integer sort_order
        boolean featured
        integer drop_price
        timestamptz created_at
        integer production_minimum
    }

    drop_term_products {
        uuid id PK
        uuid term_version_id FK
        uuid product_id FK
        integer production_minimum
        integer sort_order
        boolean featured
        text product_name_snapshot
    }

    drop_term_variants {
        uuid id PK
        uuid term_product_id FK
        uuid variant_id FK
        text sku_snapshot
        integer preorder_price
        integer required_advance
    }

    drop_term_versions {
        uuid id PK
        uuid drop_id FK
        integer version
        text state
        timestamptz starts_at
        timestamptz closes_at
        date estimated_delivery_start
        date estimated_delivery_end
        text payment_rule
        integer correction_window_minutes
        text reason
        uuid actor_id FK
        timestamptz created_at
    }

    drop_variants {
        uuid id PK
        uuid drop_product_id FK
        uuid variant_id FK
        integer preorder_price
        integer required_advance
        timestamptz created_at
        timestamptz updated_at
    }

    drops {
        uuid id PK
        text code UK
        text name
        text slug UK
        text theme
        text description
        text status
        timestamptz starts_at
        timestamptz closes_at
        date estimated_production_start
        date estimated_delivery_start
        date estimated_delivery_end
        text payment_rule
        integer advance_amount
        integer minimum_order_threshold
        text social_post_url
        timestamptz created_at
        timestamptz updated_at
        integer correction_window_minutes
        integer active_terms_version
        timestamptz scheduled_at
        timestamptz activated_at
        timestamptz closed_at
        timestamptz finalized_at
        timestamptz production_completed_at
        timestamptz cancelled_at
        timestamptz archived_at
    }

    financial_document_counters {
        text document_type PK
        integer document_year PK
        bigint last_value
    }

    financial_document_events {
        uuid id PK
        uuid document_id FK
        text event_type
        text from_status
        text to_status
        text reason
        text actor_type
        uuid actor_id
        timestamptz occurred_at
    }

    financial_documents {
        uuid id PK
        uuid order_id FK
        uuid payment_id FK
        uuid parent_document_id FK
        text document_number UK
        text document_type
        text status
        text currency
        integer amount
        text reason
        jsonb snapshot
        text content_hash
        text template_version
        text idempotency_key UK
        timestamptz issued_at
        timestamptz voided_at
        timestamptz reversed_at
        timestamptz created_at
        timestamptz updated_at
    }

    hero_slides {
        uuid id PK
        text desktop_object_key
        text desktop_image_url
        text mobile_object_key
        text mobile_image_url
        text alt_text
        text destination_url
        integer sort_order
        text status
        timestamptz created_at
        timestamptz updated_at
        timestamptz deleted_at
    }

    idempotency_records {
        text key PK
        text operation
        text request_hash
        text resource_type
        uuid resource_id
        integer response_status
        jsonb response_body
        timestamptz created_at
    }

    inventory_balances {
        uuid variant_id FK, PK
        uuid location_id FK, PK
        integer on_hand_quantity
        integer reserved_quantity
        timestamptz updated_at
    }

    inventory_locations {
        uuid id PK
        text code UK
        text name
        boolean active
        timestamptz created_at
        timestamptz updated_at
    }

    inventory_movements {
        uuid id PK
        uuid variant_id FK
        uuid location_id FK
        integer quantity_delta
        text reason
        text note
        text source_type
        uuid source_id
        text actor_type
        uuid actor_id
        text idempotency_key UK
        timestamptz created_at
        integer resulting_on_hand_quantity
    }

    lifecycle_transitions {
        uuid id PK
        text aggregate_type
        uuid aggregate_id
        text from_state
        text to_state
        text reason
        text actor_type
        uuid actor_id
        text idempotency_key
        timestamptz created_at
        text request_hash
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
        integer unit_price
        integer quantity
        integer line_total
        text fulfillment_type
        timestamptz created_at
        integer unit_shipping_weight_grams
        uuid drop_term_variant_id FK
        integer required_advance_snapshot
        integer cancelled_quantity
        integer allocated_quantity
    }

    order_number_counters {
        date order_date PK
        bigint last_value
    }

    orders {
        uuid id PK
        text order_number UK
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
        integer subtotal
        integer delivery_charge
        integer discount
        integer total
        integer advance_required
        integer amount_due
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
        text delivery_zone
        integer rounding_adjustment
        uuid coupon_id FK
        text coupon_code
        text coupon_type
        integer coupon_discount
        integer coupon_shipping_discount
        text billing_name
        text billing_address
        integer substitution_adjustment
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

    payment_attempt_commands {
        uuid id PK
        uuid payment_attempt_id FK
        text idempotency_key UK
        text operation
        text request_hash
        timestamptz created_at
    }

    payment_attempts {
        uuid id PK
        uuid order_id FK
        uuid customer_id FK
        text method
        integer amount
        text currency
        text sender_phone
        text external_reference
        text status
        text rejection_reason
        uuid verified_payment_id FK, UK
        text idempotency_key UK
        text request_hash
        text actor_type
        uuid actor_id
        timestamptz created_at
        timestamptz updated_at
        text rejection_note
        uuid replaces_attempt_id FK
        timestamptz correction_deadline
    }

    payments {
        uuid id PK
        uuid order_id FK
        uuid parent_payment_id FK
        text kind
        integer amount
        text currency
        text method
        text status
        text external_reference
        text reason
        text actor_type
        uuid actor_id
        text idempotency_key UK
        timestamptz created_at
        timestamptz updated_at
        text request_hash
        text settlement_stage
    }

    preorder_cancellation_requests {
        uuid id PK
        uuid order_id FK
        text status
        text reason
        text actor_type
        uuid actor_id
        timestamptz resolved_at
        timestamptz created_at
    }

    preorder_line_cancellations {
        uuid id PK
        uuid order_item_id FK
        integer quantity
        text reason
        text actor_type
        uuid actor_id
        text idempotency_key UK
        timestamptz created_at
    }

    product_content_sections {
        uuid id PK
        uuid product_id FK
        text section_type
        text title
        text body
        integer sort_order
        timestamptz created_at
        timestamptz updated_at
    }

    product_specifications {
        uuid id PK
        uuid product_id FK
        text label
        text value
        integer sort_order
        timestamptz created_at
        timestamptz updated_at
    }

    product_images {
        uuid id PK
        uuid product_id FK
        text object_key
        text url
        text alt_text
        text image_type
        integer sort_order
        boolean is_primary
        timestamptz created_at
        timestamptz updated_at
        timestamptz deleted_at
    }

    product_option_values {
        uuid id PK
        uuid product_option_id FK
        text label
        text swatch_hex
        text image_url
        integer sort_order
        boolean active
        timestamptz created_at
        timestamptz updated_at
    }

    product_options {
        uuid id PK
        uuid product_id FK
        text name
        text presentation_type
        integer sort_order
        boolean active
        timestamptz created_at
        timestamptz updated_at
    }

    product_reviews {
        uuid id PK
        uuid product_id FK
        uuid customer_id FK
        text customer_name
        text location
        integer rating
        text comment
        text status
        timestamptz created_at
        timestamptz updated_at
    }

    product_sales {
        uuid id PK
        uuid product_id FK
        uuid variant_id FK
        integer sale_price
        text label
        timestamptz starts_at
        timestamptz ends_at
        boolean active
        timestamptz created_at
        timestamptz updated_at
    }

    product_variants {
        uuid id PK
        uuid product_id FK
        integer price_override
        boolean active
        timestamptz created_at
        timestamptz updated_at
        text sku
        text combination_key
        integer shipping_weight_grams
    }

    production_allocations {
        uuid id PK
        uuid production_plan_item_id FK
        uuid order_item_id FK
        integer committed_quantity
        integer accepted_quantity
        integer cancelled_quantity
        timestamptz priority_at
    }

    production_batch_commands {
        uuid id PK
        uuid production_batch_id FK
        text operation
        text idempotency_key UK
        text request_hash
        timestamptz created_at
    }

    production_batch_items {
        uuid id PK
        uuid production_batch_id FK
        uuid production_plan_item_id FK
        integer committed_quantity
        integer accepted_quantity
        integer rejected_quantity
        integer surplus_quantity
    }

    production_batches {
        uuid id PK
        text batch_number UK
        uuid drop_id FK
        uuid production_plan_id FK
        uuid vendor_id FK
        uuid replaces_batch_id FK
        text status
        text reason
        timestamptz started_at
        timestamptz completed_at
        timestamptz created_at
        timestamptz updated_at
    }

    production_plan_items {
        uuid id PK
        uuid production_plan_id FK
        uuid drop_term_variant_id FK
        integer quantity
        text minimum_decision
        integer source_price
        integer source_required_advance
    }

    production_plans {
        uuid id PK
        uuid drop_id FK
        uuid term_version_id FK
        integer version
        text status
        text reason
        uuid actor_id FK
        text idempotency_key UK
        text request_hash
        timestamptz created_at
    }

    production_shortages {
        uuid id PK
        uuid production_batch_item_id FK, UK
        uuid production_plan_item_id FK
        integer quantity
        integer resolved_quantity
        text status
        timestamptz created_at
        timestamptz resolved_at
    }

    production_substitution_decisions {
        uuid id PK
        uuid substitution_id FK
        text idempotency_key UK
        text request_hash
        timestamptz created_at
        text decision
        text contact_evidence
        text reason
        text actor_type
        uuid actor_id
    }

    production_substitutions {
        uuid id PK
        uuid production_allocation_id FK
        uuid replacement_variant_id FK
        integer quantity
        text decision
        integer price_adjustment
        text contact_evidence
        text reason
        timestamptz deadline
        text idempotency_key UK
        text request_hash
        uuid decided_by FK
        timestamptz decided_at
        timestamptz created_at
    }

    products {
        uuid id PK
        uuid category_id FK
        text name
        text slug UK
        text description
        integer base_price
        text status
        timestamptz created_at
        timestamptz updated_at
        boolean is_featured
        text product_code
        text short_description
        text long_description
        text selling_mode
    }

    refund_obligations {
        uuid id PK
        uuid order_id FK
        text source_type
        uuid source_id
        integer amount
        integer settled_amount
        text status
        text reason
        timestamptz created_at
        timestamptz updated_at
    }

    return_items {
        uuid id PK
        uuid return_id FK
        uuid order_item_id FK
        integer quantity
        text disposition
        integer refund_amount
    }

    returns {
        uuid id PK
        uuid order_id FK
        text status
        text actor_type
        uuid actor_id
        text reason
        text idempotency_key UK
        timestamptz created_at
        timestamptz updated_at
        text request_hash
        uuid replacement_order_id FK, UK
    }

    service_reviews {
        uuid id PK
        uuid customer_id FK, UK
        text customer_name
        text location
        integer rating
        text comment
        text status
        timestamptz created_at
        timestamptz updated_at
    }

    stock_reservations {
        uuid id PK
        uuid order_item_id FK, UK
        uuid variant_id FK
        uuid location_id FK
        integer quantity
        text state
        text idempotency_key UK
        timestamptz created_at
        timestamptz released_at
        timestamptz consumed_at
    }

    users {
        uuid id PK
        text name
        text email UK
        text password_hash
        text role
        text status
        timestamptz last_login_at
        timestamptz created_at
        timestamptz updated_at
        bigint auth_version
    }

    variant_option_values {
        uuid variant_id FK, PK
        uuid option_value_id FK, PK
    }

    vendors {
        uuid id PK
        text code UK
        text name
        text contact_name
        text phone
        text email
        text notes
        boolean active
        timestamptz created_at
        timestamptz updated_at
    }

    categories o|--o{ categories : "categories_parent_category_id_fkey / DELETE RESTRICT"
    categories ||--o{ products : "products_category_id_fkey / DELETE NO ACTION"
    coupons ||--o{ coupon_drop_scopes : "coupon_drop_scopes_coupon_id_fkey / DELETE CASCADE"
    coupons ||--o{ coupon_product_scopes : "coupon_product_scopes_coupon_id_fkey / DELETE CASCADE"
    coupons ||--o{ coupon_redemptions : "coupon_redemptions_coupon_id_fkey / DELETE RESTRICT"
    coupons o|--o{ orders : "orders_coupon_id_fkey / DELETE SET NULL"
    customers ||--o{ coupon_redemptions : "coupon_redemptions_customer_id_fkey / DELETE RESTRICT"
	customers ||--o{ customer_auth_challenges : "customer_auth_challenges_customer_id_fkey / DELETE CASCADE"
	customers ||--o{ customer_password_reset_sessions : "customer_password_reset_sessions_customer_id_fkey / DELETE CASCADE"
    customers o|--o{ customer_notices : "customer_notices_customer_id_fkey / DELETE SET NULL"
    customers o|--o{ orders : "orders_customer_id_fkey / DELETE SET NULL"
    customers ||--o{ payment_attempts : "payment_attempts_customer_id_fkey / DELETE RESTRICT"
    customers ||--o{ product_reviews : "product_reviews_customer_id_fkey / DELETE CASCADE"
    customers ||--o| service_reviews : "service_reviews_customer_id_fkey / DELETE CASCADE"
	customer_registrations ||--o{ customer_auth_challenges : "customer_auth_challenges_registration_id_fkey / DELETE CASCADE"
    deliveries o|--o{ courier_events : "courier_events_delivery_id_fkey / DELETE RESTRICT"
    business_profiles ||--o{ business_social_links : "business_social_links_business_profile_id_fkey / DELETE CASCADE"
    email_subscriptions ||--o{ email_subscription_events : "email_subscription_events_subscription_id_fkey / DELETE RESTRICT"
    customers o|--o{ support_requests : "support_requests_customer_id_fkey / DELETE SET NULL"
    orders o|--o{ support_requests : "support_requests_order_id_fkey / DELETE RESTRICT"
    support_requests ||--o{ support_request_entries : "support_request_entries_support_request_id_fkey / DELETE RESTRICT"
    users o|--o{ support_requests : "support_requests_assigned_user_id_fkey / DELETE SET NULL"
    users ||--o{ support_request_entries : "support_request_entries_created_by_fkey / DELETE RESTRICT"
    users o|--o{ email_subscription_events : "email_subscription_events_actor_id_fkey / DELETE SET NULL"
    deliveries ||--o{ delivery_attempts : "delivery_attempts_delivery_id_fkey / DELETE RESTRICT"
    drop_products ||--o{ drop_variants : "drop_variants_drop_product_id_fkey / DELETE CASCADE"
    drop_term_products ||--o{ drop_term_variants : "drop_term_variants_term_product_id_fkey / DELETE RESTRICT"
    drop_term_variants o|--o{ order_items : "order_items_drop_term_variant_id_fkey / DELETE RESTRICT"
    drop_term_variants ||--o{ production_plan_items : "production_plan_items_drop_term_variant_id_fkey / DELETE RESTRICT"
    drop_term_versions ||--o{ drop_term_products : "drop_term_products_term_version_id_fkey / DELETE RESTRICT"
    drop_term_versions ||--o{ production_plans : "production_plans_term_version_id_fkey / DELETE RESTRICT"
    drops ||--o{ coupon_drop_scopes : "coupon_drop_scopes_drop_id_fkey / DELETE CASCADE"
    drops o|--o{ customer_notices : "customer_notices_drop_id_fkey / DELETE SET NULL"
    drops ||--o{ drop_products : "drop_products_drop_id_fkey / DELETE CASCADE"
    drops ||--o{ drop_term_versions : "drop_term_versions_drop_id_fkey / DELETE RESTRICT"
    drops o|--o{ order_items : "order_items_drop_id_fkey / DELETE SET NULL"
    drops ||--o{ production_batches : "production_batches_drop_id_fkey / DELETE RESTRICT"
    drops ||--o{ production_plans : "production_plans_drop_id_fkey / DELETE RESTRICT"
    financial_documents ||--o{ financial_document_events : "financial_document_events_document_id_fkey / DELETE RESTRICT"
    financial_documents o|--o{ financial_documents : "financial_documents_parent_document_id_fkey / DELETE RESTRICT"
    inventory_locations ||--o{ inventory_balances : "inventory_balances_location_id_fkey / DELETE RESTRICT"
    inventory_locations ||--o{ inventory_movements : "inventory_movements_location_id_fkey / DELETE RESTRICT"
    inventory_locations ||--o{ stock_reservations : "stock_reservations_location_id_fkey / DELETE RESTRICT"
    order_items ||--o{ preorder_line_cancellations : "preorder_line_cancellations_order_item_id_fkey / DELETE RESTRICT"
    order_items ||--o{ production_allocations : "production_allocations_order_item_id_fkey / DELETE RESTRICT"
    order_items ||--o{ return_items : "return_items_order_item_id_fkey / DELETE RESTRICT"
    order_items ||--o| stock_reservations : "stock_reservations_order_item_id_fkey / DELETE RESTRICT"
    orders ||--o| coupon_redemptions : "coupon_redemptions_order_id_fkey / DELETE RESTRICT"
    orders o|--o{ courier_events : "courier_events_order_id_fkey / DELETE RESTRICT"
    orders o|--o{ customer_notices : "customer_notices_order_id_fkey / DELETE SET NULL"
    orders ||--o| deliveries : "deliveries_order_id_fkey / DELETE RESTRICT"
    orders ||--o{ delivery_attempts : "delivery_attempts_order_id_fkey / DELETE RESTRICT"
    orders ||--o{ financial_documents : "financial_documents_order_id_fkey / DELETE RESTRICT"
    orders ||--o{ order_items : "order_items_order_id_fkey / DELETE CASCADE"
    orders ||--o{ payment_attempts : "payment_attempts_order_id_fkey / DELETE RESTRICT"
    orders ||--o{ payments : "payments_order_id_fkey / DELETE RESTRICT"
    orders ||--o{ preorder_cancellation_requests : "preorder_cancellation_requests_order_id_fkey / DELETE RESTRICT"
    orders ||--o{ refund_obligations : "refund_obligations_order_id_fkey / DELETE RESTRICT"
    orders ||--o{ returns : "returns_order_id_fkey / DELETE RESTRICT"
    orders o|--o| returns : "returns_replacement_order_id_fkey / DELETE RESTRICT"
    outbox_events ||--o{ customer_notices : "customer_notices_outbox_event_id_fkey / DELETE RESTRICT"
    payment_attempts ||--o{ payment_attempt_commands : "payment_attempt_commands_payment_attempt_id_fkey / DELETE RESTRICT"
    payment_attempts o|--o{ payment_attempts : "payment_attempts_replaces_attempt_id_fkey / DELETE RESTRICT"
    payments o|--o{ financial_documents : "financial_documents_payment_id_fkey / DELETE RESTRICT"
    payments o|--o| payment_attempts : "payment_attempts_verified_payment_id_fkey / DELETE RESTRICT"
    payments o|--o{ payments : "payments_parent_payment_id_fkey / DELETE RESTRICT"
    product_option_values ||--o{ variant_option_values : "variant_option_values_option_value_id_fkey / DELETE RESTRICT"
    product_options ||--o{ product_option_values : "product_option_values_product_option_id_fkey / DELETE RESTRICT"
    product_variants ||--o{ drop_term_variants : "drop_term_variants_variant_id_fkey / DELETE RESTRICT"
    product_variants ||--o{ drop_variants : "drop_variants_variant_id_fkey / DELETE RESTRICT"
    product_variants ||--o{ inventory_balances : "inventory_balances_variant_id_fkey / DELETE RESTRICT"
    product_variants ||--o{ inventory_movements : "inventory_movements_variant_id_fkey / DELETE RESTRICT"
    product_variants o|--o{ order_items : "order_items_variant_id_fkey / DELETE SET NULL"
    product_variants o|--o{ product_sales : "product_sales_variant_belongs_to_product / DELETE CASCADE"
    product_variants o|--o{ production_substitutions : "production_substitutions_replacement_variant_id_fkey / DELETE RESTRICT"
    product_variants ||--o{ stock_reservations : "stock_reservations_variant_id_fkey / DELETE RESTRICT"
    product_variants ||--o{ variant_option_values : "variant_option_values_variant_id_fkey / DELETE RESTRICT"
    production_allocations ||--o{ production_substitutions : "production_substitutions_production_allocation_id_fkey / DELETE RESTRICT"
    production_batch_items ||--o| production_shortages : "production_shortages_production_batch_item_id_fkey / DELETE RESTRICT"
    production_batches ||--o{ production_batch_commands : "production_batch_commands_production_batch_id_fkey / DELETE RESTRICT"
    production_batches ||--o{ production_batch_items : "production_batch_items_production_batch_id_fkey / DELETE RESTRICT"
    production_batches o|--o{ production_batches : "production_batches_replaces_batch_id_fkey / DELETE RESTRICT"
    production_plan_items ||--o{ production_allocations : "production_allocations_production_plan_item_id_fkey / DELETE RESTRICT"
    production_plan_items ||--o{ production_batch_items : "production_batch_items_production_plan_item_id_fkey / DELETE RESTRICT"
    production_plan_items ||--o{ production_shortages : "production_shortages_production_plan_item_id_fkey / DELETE RESTRICT"
    production_plans ||--o{ production_batches : "production_batches_production_plan_id_fkey / DELETE RESTRICT"
    production_plans ||--o{ production_plan_items : "production_plan_items_production_plan_id_fkey / DELETE RESTRICT"
    production_substitutions ||--o{ production_substitution_decisions : "production_substitution_decisions_substitution_id_fkey / DELETE RESTRICT"
    products ||--o{ coupon_product_scopes : "coupon_product_scopes_product_id_fkey / DELETE CASCADE"
    products ||--o{ drop_products : "drop_products_product_id_fkey / DELETE RESTRICT"
    products ||--o{ drop_term_products : "drop_term_products_product_id_fkey / DELETE RESTRICT"
    products o|--o{ order_items : "order_items_product_id_fkey / DELETE SET NULL"
    products ||--o{ product_content_sections : "product_content_sections_product_id_fkey / DELETE CASCADE"
    products ||--o{ product_specifications : "product_specifications_product_id_fkey / DELETE CASCADE"
    products ||--o{ product_images : "product_images_product_id_fkey / DELETE CASCADE"
    products ||--o{ product_options : "product_options_product_id_fkey / DELETE RESTRICT"
    products ||--o{ product_reviews : "product_reviews_product_id_fkey / DELETE CASCADE"
    products ||--o{ product_sales : "product_sales_product_id_fkey / DELETE CASCADE"
    products ||--o{ product_variants : "product_variants_product_id_fkey / DELETE RESTRICT"
    returns ||--o{ return_items : "return_items_return_id_fkey / DELETE RESTRICT"
    users ||--o{ admin_permissions : "admin_permissions_user_id_fkey / DELETE CASCADE"
    users o|--o{ drop_term_versions : "drop_term_versions_actor_id_fkey / DELETE SET NULL"
    users o|--o{ production_plans : "production_plans_actor_id_fkey / DELETE SET NULL"
    users o|--o{ production_substitutions : "production_substitutions_decided_by_fkey / DELETE SET NULL"
    vendors ||--o{ production_batches : "production_batches_vendor_id_fkey / DELETE RESTRICT"
```

## Cardinality key

- `||`: exactly one
- `o|`: zero or one
- `o{`: zero or many

Relationship labels show the PostgreSQL foreign-key constraint name and its `ON DELETE` action. Composite unique keys are documented in the schema reference rather than misrepresented as per-column `UK` markers.
