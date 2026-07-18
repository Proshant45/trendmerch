-- +goose Up
--
-- PostgreSQL database dump
--


-- Dumped from database version 16.14
-- Dumped by pg_dump version 16.14

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: btree_gist; Type: EXTENSION; Schema: -; Owner: -
--

CREATE EXTENSION IF NOT EXISTS btree_gist WITH SCHEMA public;


--
-- Name: EXTENSION btree_gist; Type: COMMENT; Schema: -; Owner: -
--

COMMENT ON EXTENSION btree_gist IS 'support for indexing common datatypes in GiST';


SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: admin_permissions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.admin_permissions (
    user_id uuid NOT NULL,
    permission text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT admin_permissions_permission_check CHECK ((permission = ANY (ARRAY['catalog.manage'::text, 'inventory.adjust'::text, 'orders.manage'::text, 'payments.manage'::text, 'promotions.manage'::text, 'drops.manage'::text, 'drops.activate'::text, 'drops.cancel'::text, 'drops.finalize'::text, 'drops.production.manage'::text, 'drops.minimum.override'::text, 'drops.promise.change'::text, 'drops.ready_stock.restore'::text, 'refunds.manage'::text])))
);


--
-- Name: business_profiles; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.business_profiles (
    id uuid NOT NULL,
    trading_name text NOT NULL,
    legal_name text,
    address text NOT NULL,
    phone text NOT NULL,
    email text,
    logo_url text,
    currency text DEFAULT 'BDT'::text NOT NULL,
    timezone text DEFAULT 'Asia/Dhaka'::text NOT NULL,
    tax_identifier text,
    tax_invoice_enabled boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT business_profiles_address_check CHECK ((length(btrim(address)) > 0)),
    CONSTRAINT business_profiles_currency_check CHECK ((currency = 'BDT'::text)),
    CONSTRAINT business_profiles_phone_check CHECK ((length(btrim(phone)) > 0)),
    CONSTRAINT business_profiles_timezone_check CHECK ((timezone = 'Asia/Dhaka'::text)),
    CONSTRAINT business_profiles_trading_name_check CHECK ((length(btrim(trading_name)) > 0))
);


--
-- Name: categories; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.categories (
    id uuid NOT NULL,
    name text NOT NULL,
    slug text NOT NULL,
    description text,
    sort_order integer DEFAULT 0 NOT NULL,
    status text DEFAULT 'active'::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    parent_category_id uuid,
    image_object_key text,
    image_url text,
    image_alt_text text
);


--
-- Name: coupon_drop_scopes; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.coupon_drop_scopes (
    coupon_id uuid NOT NULL,
    drop_id uuid NOT NULL
);


--
-- Name: coupon_product_scopes; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.coupon_product_scopes (
    coupon_id uuid NOT NULL,
    product_id uuid NOT NULL
);


--
-- Name: coupon_redemptions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.coupon_redemptions (
    id uuid NOT NULL,
    coupon_id uuid NOT NULL,
    order_id uuid NOT NULL,
    customer_id uuid NOT NULL,
    code text NOT NULL,
    discount integer DEFAULT 0 NOT NULL,
    shipping_discount integer DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT coupon_redemptions_discount_check CHECK ((discount >= 0)),
    CONSTRAINT coupon_redemptions_shipping_discount_check CHECK ((shipping_discount >= 0))
);


--
-- Name: coupons; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.coupons (
    id uuid NOT NULL,
    code text NOT NULL,
    discount_type text NOT NULL,
    value integer NOT NULL,
    max_discount integer,
    minimum_subtotal integer DEFAULT 0 NOT NULL,
    starts_at timestamp with time zone,
    ends_at timestamp with time zone,
    usage_limit integer,
    per_customer_limit integer,
    active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    eligible_order_types text[] DEFAULT ARRAY['ready_stock'::text] NOT NULL,
    reduces_required_advance boolean DEFAULT false NOT NULL,
    CONSTRAINT coupons_check CHECK (((ends_at IS NULL) OR (starts_at IS NULL) OR (ends_at > starts_at))),
    CONSTRAINT coupons_check1 CHECK (((discount_type <> 'percentage'::text) OR ((value >= 1) AND (value <= 100)))),
    CONSTRAINT coupons_check2 CHECK (((discount_type <> 'fixed'::text) OR (value > 0))),
    CONSTRAINT coupons_check3 CHECK (((discount_type <> 'free_shipping'::text) OR (value = 0))),
    CONSTRAINT coupons_discount_type_check CHECK ((discount_type = ANY (ARRAY['percentage'::text, 'fixed'::text, 'free_shipping'::text]))),
    CONSTRAINT coupons_max_discount_check CHECK (((max_discount IS NULL) OR (max_discount >= 0))),
    CONSTRAINT coupons_minimum_subtotal_check CHECK ((minimum_subtotal >= 0)),
    CONSTRAINT coupons_per_customer_limit_check CHECK (((per_customer_limit IS NULL) OR (per_customer_limit > 0))),
    CONSTRAINT coupons_usage_limit_check CHECK (((usage_limit IS NULL) OR (usage_limit > 0))),
    CONSTRAINT coupons_value_check CHECK ((value >= 0))
);


--
-- Name: courier_events; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.courier_events (
    id uuid NOT NULL,
    provider text NOT NULL,
    delivery_id uuid,
    order_id uuid,
    consignment_id text,
    merchant_order_id text,
    event_name text NOT NULL,
    provider_status text,
    provider_timestamp timestamp with time zone,
    payload jsonb NOT NULL,
    collected_amount integer,
    invoice_id text,
    return_reference text,
    deduplication_hash text NOT NULL,
    processing_state text DEFAULT 'pending'::text NOT NULL,
    processing_error text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    processed_at timestamp with time zone,
    reason text,
    return_type text,
    delivery_fee integer,
    CONSTRAINT courier_events_collected_amount_check CHECK ((collected_amount >= 0)),
    CONSTRAINT courier_events_delivery_fee_check CHECK ((delivery_fee >= 0)),
    CONSTRAINT courier_events_processing_state_check CHECK ((processing_state = ANY (ARRAY['pending'::text, 'applied'::text, 'needs_review'::text, 'unmatched'::text])))
);


--
-- Name: courier_tokens; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.courier_tokens (
    provider text NOT NULL,
    encrypted_access_token bytea NOT NULL,
    encrypted_refresh_token bytea,
    expires_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: customer_notices; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.customer_notices (
    id uuid NOT NULL,
    outbox_event_id uuid NOT NULL,
    customer_id uuid,
    order_id uuid,
    drop_id uuid,
    event_type text NOT NULL,
    channel text NOT NULL,
    destination text NOT NULL,
    payload jsonb NOT NULL,
    status text NOT NULL,
    attempt_count integer DEFAULT 0 NOT NULL,
    next_attempt_at timestamp with time zone DEFAULT now() NOT NULL,
    last_error text,
    delivered_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT customer_notices_channel_check CHECK ((channel = ANY (ARRAY['sms'::text, 'email'::text]))),
    CONSTRAINT customer_notices_status_check CHECK ((status = ANY (ARRAY['pending'::text, 'processing'::text, 'delivered'::text, 'failed'::text, 'dead'::text])))
);


--
-- Name: customer_otps; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.customer_otps (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    phone_normalized text NOT NULL,
    otp_code text NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    attempts integer DEFAULT 0 NOT NULL,
    verified boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: customers; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.customers (
    id uuid NOT NULL,
    name text,
    phone_raw text NOT NULL,
    phone_normalized text NOT NULL,
    email text,
    default_district text,
    default_area text,
    default_address text,
    failed_delivery_count integer DEFAULT 0 NOT NULL,
    successful_order_count integer DEFAULT 0 NOT NULL,
    notes text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT customers_failed_delivery_count_check CHECK ((failed_delivery_count >= 0)),
    CONSTRAINT customers_successful_order_count_check CHECK ((successful_order_count >= 0))
);


--
-- Name: deliveries; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.deliveries (
    id uuid NOT NULL,
    order_id uuid NOT NULL,
    status text NOT NULL,
    provider text,
    consignment_id text,
    dispatched_at timestamp with time zone,
    delivered_at timestamp with time zone,
    returned_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    booking_state text DEFAULT 'unbooked'::text NOT NULL,
    booking_idempotency_key text,
    latest_provider_status text,
    provider_store_id bigint,
    provider_city_id bigint,
    provider_zone_id bigint,
    provider_area_id bigint,
    delivery_type integer,
    shipment_weight_grams integer,
    cod_amount integer,
    quoted_courier_fee integer,
    actual_courier_fee integer,
    special_instructions text,
    booked_at timestamp with time zone,
    provider_updated_at timestamp with time zone,
    reconciliation_required boolean DEFAULT false NOT NULL,
    reconciliation_reason text,
    CONSTRAINT deliveries_actual_courier_fee_check CHECK ((actual_courier_fee >= 0)),
    CONSTRAINT deliveries_booking_state_check CHECK ((booking_state = ANY (ARRAY['unbooked'::text, 'requesting'::text, 'booked'::text, 'unknown'::text, 'failed'::text]))),
    CONSTRAINT deliveries_cod_amount_check CHECK ((cod_amount >= 0)),
    CONSTRAINT deliveries_delivery_type_check CHECK ((delivery_type = ANY (ARRAY[48, 12]))),
    CONSTRAINT deliveries_quoted_courier_fee_check CHECK ((quoted_courier_fee >= 0)),
    CONSTRAINT deliveries_shipment_weight_grams_check CHECK ((shipment_weight_grams > 0)),
    CONSTRAINT deliveries_status_check CHECK ((status = ANY (ARRAY['ready'::text, 'dispatched'::text, 'failed'::text, 'delivered'::text, 'returned'::text])))
);


--
-- Name: delivery_attempts; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.delivery_attempts (
    id uuid NOT NULL,
    delivery_id uuid NOT NULL,
    order_id uuid NOT NULL,
    attempt_number integer NOT NULL,
    status text NOT NULL,
    failure_reason text,
    idempotency_key text NOT NULL,
    actor_type text NOT NULL,
    actor_id uuid,
    attempted_at timestamp with time zone DEFAULT now() NOT NULL,
    failed_at timestamp with time zone,
    succeeded_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT delivery_attempts_attempt_number_check CHECK ((attempt_number > 0)),
    CONSTRAINT delivery_attempts_status_check CHECK ((status = ANY (ARRAY['in_transit'::text, 'failed'::text, 'succeeded'::text])))
);


--
-- Name: drop_products; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.drop_products (
    id uuid NOT NULL,
    drop_id uuid NOT NULL,
    product_id uuid NOT NULL,
    sort_order integer DEFAULT 0 NOT NULL,
    featured boolean DEFAULT false NOT NULL,
    drop_price integer,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    production_minimum integer,
    CONSTRAINT drop_products_drop_price_check CHECK (((drop_price IS NULL) OR (drop_price >= 0))),
    CONSTRAINT drop_products_production_minimum_check CHECK (((production_minimum IS NULL) OR (production_minimum > 0)))
);


--
-- Name: drop_term_products; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.drop_term_products (
    id uuid NOT NULL,
    term_version_id uuid NOT NULL,
    product_id uuid NOT NULL,
    production_minimum integer NOT NULL,
    sort_order integer DEFAULT 0 NOT NULL,
    featured boolean DEFAULT false NOT NULL,
    product_name_snapshot text NOT NULL,
    CONSTRAINT drop_term_products_production_minimum_check CHECK ((production_minimum > 0))
);


--
-- Name: drop_term_variants; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.drop_term_variants (
    id uuid NOT NULL,
    term_product_id uuid NOT NULL,
    variant_id uuid NOT NULL,
    sku_snapshot text NOT NULL,
    preorder_price integer NOT NULL,
    required_advance integer NOT NULL,
    CONSTRAINT drop_term_variants_check CHECK (((required_advance >= 0) AND (required_advance <= preorder_price))),
    CONSTRAINT drop_term_variants_preorder_price_check CHECK ((preorder_price >= 0))
);


--
-- Name: drop_term_versions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.drop_term_versions (
    id uuid NOT NULL,
    drop_id uuid NOT NULL,
    version integer NOT NULL,
    state text NOT NULL,
    starts_at timestamp with time zone NOT NULL,
    closes_at timestamp with time zone NOT NULL,
    estimated_delivery_start date NOT NULL,
    estimated_delivery_end date NOT NULL,
    payment_rule text NOT NULL,
    correction_window_minutes integer NOT NULL,
    reason text,
    actor_id uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT drop_term_versions_correction_window_minutes_check CHECK ((correction_window_minutes > 0)),
    CONSTRAINT drop_term_versions_state_check CHECK ((state = ANY (ARRAY['scheduled'::text, 'active'::text, 'superseded'::text]))),
    CONSTRAINT drop_term_versions_version_check CHECK ((version > 0))
);


--
-- Name: drop_variants; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.drop_variants (
    id uuid NOT NULL,
    drop_product_id uuid NOT NULL,
    variant_id uuid NOT NULL,
    preorder_price integer NOT NULL,
    required_advance integer NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT drop_variants_check CHECK (((required_advance >= 0) AND (required_advance <= preorder_price))),
    CONSTRAINT drop_variants_preorder_price_check CHECK ((preorder_price >= 0))
);


--
-- Name: drops; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.drops (
    id uuid NOT NULL,
    code text NOT NULL,
    name text NOT NULL,
    slug text NOT NULL,
    theme text,
    description text,
    status text DEFAULT 'draft'::text NOT NULL,
    starts_at timestamp with time zone,
    closes_at timestamp with time zone,
    estimated_production_start date,
    estimated_delivery_start date,
    estimated_delivery_end date,
    payment_rule text DEFAULT 'advance_required'::text NOT NULL,
    advance_amount integer,
    minimum_order_threshold integer,
    social_post_url text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    correction_window_minutes integer DEFAULT 1440 NOT NULL,
    active_terms_version integer DEFAULT 0 NOT NULL,
    scheduled_at timestamp with time zone,
    activated_at timestamp with time zone,
    closed_at timestamp with time zone,
    finalized_at timestamp with time zone,
    production_completed_at timestamp with time zone,
    cancelled_at timestamp with time zone,
    archived_at timestamp with time zone,
    CONSTRAINT drops_active_terms_version_check CHECK ((active_terms_version >= 0)),
    CONSTRAINT drops_advance_amount_check CHECK (((advance_amount IS NULL) OR (advance_amount >= 0))),
    CONSTRAINT drops_check CHECK (((closes_at IS NULL) OR (starts_at IS NULL) OR (closes_at > starts_at))),
    CONSTRAINT drops_check1 CHECK (((estimated_delivery_end IS NULL) OR (estimated_delivery_start IS NULL) OR (estimated_delivery_end >= estimated_delivery_start))),
    CONSTRAINT drops_correction_window_minutes_check CHECK ((correction_window_minutes > 0)),
    CONSTRAINT drops_minimum_order_threshold_check CHECK (((minimum_order_threshold IS NULL) OR (minimum_order_threshold > 0)))
);


--
-- Name: financial_document_counters; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.financial_document_counters (
    document_type text NOT NULL,
    document_year integer NOT NULL,
    last_value bigint NOT NULL,
    CONSTRAINT financial_document_counters_last_value_check CHECK ((last_value > 0))
);


--
-- Name: financial_document_events; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.financial_document_events (
    id uuid NOT NULL,
    document_id uuid NOT NULL,
    event_type text NOT NULL,
    from_status text,
    to_status text NOT NULL,
    reason text,
    actor_type text NOT NULL,
    actor_id uuid,
    occurred_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT financial_document_events_actor_type_check CHECK ((actor_type = ANY (ARRAY['customer'::text, 'admin'::text, 'system'::text, 'courier'::text])))
);


--
-- Name: financial_documents; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.financial_documents (
    id uuid NOT NULL,
    order_id uuid NOT NULL,
    payment_id uuid,
    parent_document_id uuid,
    document_number text NOT NULL,
    document_type text NOT NULL,
    status text NOT NULL,
    currency text DEFAULT 'BDT'::text NOT NULL,
    amount integer NOT NULL,
    reason text,
    snapshot jsonb NOT NULL,
    content_hash text NOT NULL,
    template_version text NOT NULL,
    idempotency_key text NOT NULL,
    issued_at timestamp with time zone NOT NULL,
    voided_at timestamp with time zone,
    reversed_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT financial_documents_amount_check CHECK ((amount >= 0)),
    CONSTRAINT financial_documents_currency_check CHECK ((currency = 'BDT'::text)),
    CONSTRAINT financial_documents_document_type_check CHECK ((document_type = ANY (ARRAY['invoice'::text, 'receipt'::text, 'credit_note'::text, 'refund_receipt'::text]))),
    CONSTRAINT financial_documents_status_check CHECK ((status = ANY (ARRAY['due'::text, 'partially_paid'::text, 'paid'::text, 'partially_credited'::text, 'credited'::text, 'issued'::text, 'void'::text, 'reversed'::text])))
);


--
-- Name: hero_slides; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.hero_slides (
    id uuid NOT NULL,
    desktop_object_key text,
    desktop_image_url text,
    mobile_object_key text,
    mobile_image_url text,
    alt_text text DEFAULT ''::text NOT NULL,
    destination_url text NOT NULL,
    sort_order integer DEFAULT 0 NOT NULL,
    status text DEFAULT 'inactive'::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    CONSTRAINT hero_slides_sort_order_check CHECK ((sort_order >= 0)),
    CONSTRAINT hero_slides_status_check CHECK ((status = ANY (ARRAY['active'::text, 'inactive'::text])))
);


--
-- Name: homepage_sections; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.homepage_sections (
    id uuid NOT NULL,
    kind text NOT NULL,
    collection_id uuid,
    title text NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    action_label text DEFAULT ''::text NOT NULL,
    enabled boolean DEFAULT true NOT NULL,
    sort_order integer DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT homepage_sections_check CHECK (((kind = 'curated_collection'::text) = (collection_id IS NOT NULL))),
    CONSTRAINT homepage_sections_kind_check CHECK ((kind = ANY (ARRAY['categories'::text, 'new_arrivals'::text, 'on_sale'::text, 'trending_now'::text, 'active_drop'::text, 'fresh_formats'::text, 'curated_collection'::text]))),
    CONSTRAINT homepage_sections_sort_order_check CHECK ((sort_order >= 0)),
    CONSTRAINT homepage_sections_title_check CHECK ((length(btrim(title)) > 0))
);


--
-- Name: idempotency_records; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.idempotency_records (
    key text NOT NULL,
    operation text NOT NULL,
    request_hash text NOT NULL,
    resource_type text,
    resource_id uuid,
    response_status integer,
    response_body jsonb,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: inventory_balances; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.inventory_balances (
    variant_id uuid NOT NULL,
    location_id uuid NOT NULL,
    on_hand_quantity integer DEFAULT 0 NOT NULL,
    reserved_quantity integer DEFAULT 0 NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT inventory_balances_on_hand_quantity_check CHECK ((on_hand_quantity >= 0)),
    CONSTRAINT inventory_balances_reserved_quantity_check CHECK ((reserved_quantity >= 0))
);


--
-- Name: inventory_locations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.inventory_locations (
    id uuid NOT NULL,
    code text NOT NULL,
    name text NOT NULL,
    active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: inventory_movements; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.inventory_movements (
    id uuid NOT NULL,
    variant_id uuid NOT NULL,
    location_id uuid NOT NULL,
    quantity_delta integer NOT NULL,
    reason text NOT NULL,
    note text,
    source_type text,
    source_id uuid,
    actor_type text NOT NULL,
    actor_id uuid,
    idempotency_key text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    resulting_on_hand_quantity integer NOT NULL,
    CONSTRAINT inventory_movements_actor_type_check CHECK ((actor_type = ANY (ARRAY['customer'::text, 'admin'::text, 'system'::text, 'courier'::text]))),
    CONSTRAINT inventory_movements_quantity_delta_check CHECK ((quantity_delta <> 0)),
    CONSTRAINT inventory_movements_reason_check CHECK ((reason = ANY (ARRAY['initial_stock'::text, 'restock'::text, 'correction_increase'::text, 'correction_decrease'::text, 'dispatch'::text, 'return_to_stock'::text, 'damage'::text, 'loss'::text]))),
    CONSTRAINT inventory_movements_resulting_on_hand_nonnegative CHECK ((resulting_on_hand_quantity >= 0))
);


--
-- Name: lifecycle_transitions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.lifecycle_transitions (
    id uuid NOT NULL,
    aggregate_type text NOT NULL,
    aggregate_id uuid NOT NULL,
    from_state text,
    to_state text NOT NULL,
    reason text,
    actor_type text NOT NULL,
    actor_id uuid,
    idempotency_key text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    request_hash text DEFAULT ''::text NOT NULL,
    CONSTRAINT lifecycle_transitions_actor_type_check CHECK ((actor_type = ANY (ARRAY['customer'::text, 'admin'::text, 'system'::text, 'courier'::text])))
);


--
-- Name: manual_payment_methods; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.manual_payment_methods (
    method text NOT NULL,
    enabled boolean DEFAULT false NOT NULL,
    display_label text NOT NULL,
    destination text DEFAULT ''::text NOT NULL,
    instructions text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT manual_payment_methods_enabled_destination_check CHECK (((NOT enabled) OR (length(btrim(destination)) > 0))),
    CONSTRAINT manual_payment_methods_label_check CHECK ((length(btrim(display_label)) > 0)),
    CONSTRAINT manual_payment_methods_method_check CHECK ((method = ANY (ARRAY['bkash_manual'::text, 'nagad_manual'::text])))
);


--
-- Name: order_items; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.order_items (
    id uuid NOT NULL,
    order_id uuid NOT NULL,
    product_id uuid,
    variant_id uuid,
    drop_id uuid,
    product_name_snapshot text NOT NULL,
    variant_label_snapshot text,
    tshirt_type_snapshot text,
    size_snapshot text,
    color_snapshot text,
    unit_price integer NOT NULL,
    quantity integer NOT NULL,
    line_total integer NOT NULL,
    fulfillment_type text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    unit_shipping_weight_grams integer,
    drop_term_variant_id uuid,
    required_advance_snapshot integer DEFAULT 0 NOT NULL,
    cancelled_quantity integer DEFAULT 0 NOT NULL,
    allocated_quantity integer DEFAULT 0 NOT NULL,
    CONSTRAINT order_items_check CHECK (((cancelled_quantity >= 0) AND (cancelled_quantity <= quantity))),
    CONSTRAINT order_items_check1 CHECK (((allocated_quantity >= 0) AND (allocated_quantity <= quantity))),
    CONSTRAINT order_items_line_total_check CHECK ((line_total >= 0)),
    CONSTRAINT order_items_quantity_check CHECK ((quantity > 0)),
    CONSTRAINT order_items_required_advance_snapshot_check CHECK ((required_advance_snapshot >= 0)),
    CONSTRAINT order_items_unit_price_check CHECK ((unit_price >= 0)),
    CONSTRAINT order_items_unit_shipping_weight_grams_check CHECK ((unit_shipping_weight_grams > 0))
);


--
-- Name: order_number_counters; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.order_number_counters (
    order_date date NOT NULL,
    last_value bigint NOT NULL,
    CONSTRAINT order_number_counters_last_value_check CHECK ((last_value > 0))
);


--
-- Name: orders; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.orders (
    id uuid NOT NULL,
    order_number text NOT NULL,
    customer_id uuid,
    customer_name text NOT NULL,
    customer_phone_raw text NOT NULL,
    customer_phone_normalized text NOT NULL,
    customer_email text,
    delivery_address text NOT NULL,
    district text,
    area text,
    source_platform text,
    source_ref text,
    utm_source text,
    utm_medium text,
    utm_campaign text,
    order_type text NOT NULL,
    subtotal integer NOT NULL,
    delivery_charge integer DEFAULT 0 NOT NULL,
    discount integer DEFAULT 0 NOT NULL,
    total integer NOT NULL,
    advance_required integer DEFAULT 0 NOT NULL,
    amount_due integer DEFAULT 0 NOT NULL,
    payment_plan text NOT NULL,
    primary_payment_method text,
    remaining_payment_method text,
    payment_status text DEFAULT 'unpaid'::text NOT NULL,
    order_status text DEFAULT 'pending_confirmation'::text NOT NULL,
    delivery_status text DEFAULT 'not_ready'::text NOT NULL,
    notes_customer text,
    notes_admin text,
    confirmed_at timestamp with time zone,
    cancelled_at timestamp with time zone,
    completed_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    delivery_zone text DEFAULT 'inside_dhaka'::text NOT NULL,
    rounding_adjustment integer DEFAULT 0 NOT NULL,
    coupon_id uuid,
    coupon_code text,
    coupon_type text,
    coupon_discount integer DEFAULT 0 NOT NULL,
    coupon_shipping_discount integer DEFAULT 0 NOT NULL,
    billing_name text,
    billing_address text,
    substitution_adjustment integer DEFAULT 0 NOT NULL,
    CONSTRAINT orders_advance_required_check CHECK ((advance_required >= 0)),
    CONSTRAINT orders_amount_due_check CHECK ((amount_due >= 0)),
    CONSTRAINT orders_coupon_discount_check CHECK ((coupon_discount >= 0)),
    CONSTRAINT orders_coupon_shipping_discount_check CHECK ((coupon_shipping_discount >= 0)),
    CONSTRAINT orders_delivery_charge_check CHECK ((delivery_charge >= 0)),
    CONSTRAINT orders_discount_check CHECK ((discount >= 0)),
    CONSTRAINT orders_substitution_adjustment_check CHECK ((substitution_adjustment <= 0)),
    CONSTRAINT orders_subtotal_check CHECK ((subtotal >= 0)),
    CONSTRAINT orders_total_check CHECK ((total >= 0))
);


--
-- Name: outbox_events; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.outbox_events (
    id uuid NOT NULL,
    event_type text NOT NULL,
    aggregate_type text NOT NULL,
    aggregate_id uuid NOT NULL,
    payload jsonb NOT NULL,
    occurred_at timestamp with time zone DEFAULT now() NOT NULL,
    processed_at timestamp with time zone
);


--
-- Name: payment_attempt_commands; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.payment_attempt_commands (
    id uuid NOT NULL,
    payment_attempt_id uuid NOT NULL,
    idempotency_key text NOT NULL,
    operation text NOT NULL,
    request_hash text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT payment_attempt_commands_operation_check CHECK ((operation = ANY (ARRAY['verify'::text, 'reject'::text])))
);


--
-- Name: payment_attempts; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.payment_attempts (
    id uuid NOT NULL,
    order_id uuid NOT NULL,
    customer_id uuid NOT NULL,
    method text NOT NULL,
    amount integer NOT NULL,
    currency text DEFAULT 'BDT'::text NOT NULL,
    sender_phone text,
    external_reference text,
    status text NOT NULL,
    rejection_reason text,
    verified_payment_id uuid,
    idempotency_key text NOT NULL,
    request_hash text NOT NULL,
    actor_type text NOT NULL,
    actor_id uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    rejection_note text,
    replaces_attempt_id uuid,
    correction_deadline timestamp with time zone,
    CONSTRAINT payment_attempts_actor_type_check CHECK ((actor_type = ANY (ARRAY['customer'::text, 'admin'::text, 'system'::text]))),
    CONSTRAINT payment_attempts_amount_check CHECK ((amount > 0)),
    CONSTRAINT payment_attempts_currency_check CHECK ((currency = 'BDT'::text)),
    CONSTRAINT payment_attempts_rejection_reason_check CHECK (((rejection_reason IS NULL) OR (rejection_reason = ANY (ARRAY['wrong_amount'::text, 'transaction_not_found'::text, 'sender_phone_mismatch'::text, 'duplicate_payment'::text, 'suspected_fraud'::text, 'expired_window'::text, 'other'::text])))),
    CONSTRAINT payment_attempts_status_check CHECK ((status = ANY (ARRAY['submitted'::text, 'verified'::text, 'rejected'::text, 'amount_mismatch'::text, 'expired'::text, 'cancelled'::text])))
);


--
-- Name: payments; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.payments (
    id uuid NOT NULL,
    order_id uuid NOT NULL,
    parent_payment_id uuid,
    kind text NOT NULL,
    amount integer NOT NULL,
    currency text DEFAULT 'BDT'::text NOT NULL,
    method text NOT NULL,
    status text NOT NULL,
    external_reference text,
    reason text,
    actor_type text NOT NULL,
    actor_id uuid,
    idempotency_key text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    request_hash text DEFAULT ''::text NOT NULL,
    settlement_stage text,
    CONSTRAINT payments_actor_type_check CHECK ((actor_type = ANY (ARRAY['customer'::text, 'admin'::text, 'system'::text, 'courier'::text]))),
    CONSTRAINT payments_amount_check CHECK ((amount > 0)),
    CONSTRAINT payments_currency_check CHECK ((currency = 'BDT'::text)),
    CONSTRAINT payments_kind_check CHECK ((kind = ANY (ARRAY['payment'::text, 'refund'::text, 'courier_payout'::text]))),
    CONSTRAINT payments_settlement_stage_check CHECK (((settlement_stage IS NULL) OR (settlement_stage = ANY (ARRAY['customer_collected'::text, 'courier_paid_out'::text])))),
    CONSTRAINT payments_status_check CHECK ((status = ANY (ARRAY['submitted'::text, 'verified'::text, 'rejected'::text, 'completed'::text, 'failed'::text])))
);


--
-- Name: preorder_cancellation_requests; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.preorder_cancellation_requests (
    id uuid NOT NULL,
    order_id uuid NOT NULL,
    status text NOT NULL,
    reason text NOT NULL,
    actor_type text NOT NULL,
    actor_id uuid,
    resolved_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT preorder_cancellation_requests_actor_type_check CHECK ((actor_type = ANY (ARRAY['customer'::text, 'admin'::text, 'system'::text]))),
    CONSTRAINT preorder_cancellation_requests_status_check CHECK ((status = ANY (ARRAY['pending'::text, 'approved'::text, 'rejected'::text, 'superseded'::text])))
);


--
-- Name: preorder_line_cancellations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.preorder_line_cancellations (
    id uuid NOT NULL,
    order_item_id uuid NOT NULL,
    quantity integer NOT NULL,
    reason text NOT NULL,
    actor_type text NOT NULL,
    actor_id uuid,
    idempotency_key text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT preorder_line_cancellations_actor_type_check CHECK ((actor_type = ANY (ARRAY['customer'::text, 'admin'::text, 'system'::text]))),
    CONSTRAINT preorder_line_cancellations_quantity_check CHECK ((quantity > 0))
);


--
-- Name: product_content_sections; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.product_content_sections (
    id uuid NOT NULL,
    product_id uuid NOT NULL,
    section_type text NOT NULL,
    title text NOT NULL,
    body text NOT NULL,
    sort_order integer DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT product_content_sections_sort_order_check CHECK ((sort_order >= 0))
);


--
-- Name: product_images; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.product_images (
    id uuid NOT NULL,
    product_id uuid NOT NULL,
    object_key text NOT NULL,
    url text NOT NULL,
    alt_text text,
    image_type text NOT NULL,
    sort_order integer DEFAULT 0 NOT NULL,
    is_primary boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone
);


--
-- Name: product_option_values; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.product_option_values (
    id uuid NOT NULL,
    product_option_id uuid NOT NULL,
    label text NOT NULL,
    swatch_hex text,
    image_url text,
    sort_order integer DEFAULT 0 NOT NULL,
    active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: product_options; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.product_options (
    id uuid NOT NULL,
    product_id uuid NOT NULL,
    name text NOT NULL,
    presentation_type text DEFAULT 'text'::text NOT NULL,
    sort_order integer DEFAULT 0 NOT NULL,
    active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT product_options_presentation_type_check CHECK ((presentation_type = ANY (ARRAY['text'::text, 'color'::text, 'image'::text])))
);


--
-- Name: product_reviews; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.product_reviews (
    id uuid NOT NULL,
    product_id uuid NOT NULL,
    customer_id uuid NOT NULL,
    customer_name text NOT NULL,
    location text,
    rating integer NOT NULL,
    comment text NOT NULL,
    status text DEFAULT 'pending'::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT product_reviews_rating_check CHECK (((rating >= 1) AND (rating <= 5)))
);


--
-- Name: product_sales; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.product_sales (
    id uuid NOT NULL,
    product_id uuid NOT NULL,
    variant_id uuid,
    sale_price integer NOT NULL,
    label text DEFAULT ''::text NOT NULL,
    starts_at timestamp with time zone NOT NULL,
    ends_at timestamp with time zone NOT NULL,
    active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT product_sales_check CHECK ((ends_at > starts_at)),
    CONSTRAINT product_sales_sale_price_check CHECK ((sale_price >= 0))
);


--
-- Name: product_variants; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.product_variants (
    id uuid NOT NULL,
    product_id uuid NOT NULL,
    sku text,
    combination_key text,
    price_override integer,
    active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    shipping_weight_grams integer,
    CONSTRAINT product_variants_price_override_check CHECK (((price_override IS NULL) OR (price_override >= 0))),
    CONSTRAINT product_variants_shipping_weight_grams_check CHECK ((shipping_weight_grams > 0))
);


--
-- Name: production_allocations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.production_allocations (
    id uuid NOT NULL,
    production_plan_item_id uuid NOT NULL,
    order_item_id uuid NOT NULL,
    committed_quantity integer NOT NULL,
    accepted_quantity integer DEFAULT 0 NOT NULL,
    cancelled_quantity integer DEFAULT 0 NOT NULL,
    priority_at timestamp with time zone NOT NULL,
    CONSTRAINT production_allocations_check CHECK (((accepted_quantity >= 0) AND (accepted_quantity <= committed_quantity))),
    CONSTRAINT production_allocations_check1 CHECK (((cancelled_quantity >= 0) AND (cancelled_quantity <= committed_quantity))),
    CONSTRAINT production_allocations_committed_quantity_check CHECK ((committed_quantity > 0))
);


--
-- Name: production_batch_commands; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.production_batch_commands (
    id uuid NOT NULL,
    production_batch_id uuid NOT NULL,
    operation text NOT NULL,
    idempotency_key text NOT NULL,
    request_hash text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: production_batch_items; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.production_batch_items (
    id uuid NOT NULL,
    production_batch_id uuid NOT NULL,
    production_plan_item_id uuid NOT NULL,
    committed_quantity integer NOT NULL,
    accepted_quantity integer DEFAULT 0 NOT NULL,
    rejected_quantity integer DEFAULT 0 NOT NULL,
    surplus_quantity integer DEFAULT 0 NOT NULL,
    CONSTRAINT production_batch_items_accepted_quantity_check CHECK ((accepted_quantity >= 0)),
    CONSTRAINT production_batch_items_committed_quantity_check CHECK ((committed_quantity > 0)),
    CONSTRAINT production_batch_items_rejected_quantity_check CHECK ((rejected_quantity >= 0)),
    CONSTRAINT production_batch_items_surplus_quantity_check CHECK ((surplus_quantity >= 0))
);


--
-- Name: production_batches; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.production_batches (
    id uuid NOT NULL,
    batch_number text NOT NULL,
    drop_id uuid NOT NULL,
    production_plan_id uuid NOT NULL,
    vendor_id uuid NOT NULL,
    replaces_batch_id uuid,
    status text NOT NULL,
    reason text,
    started_at timestamp with time zone,
    completed_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT production_batches_status_check CHECK ((status = ANY (ARRAY['draft'::text, 'started'::text, 'completed'::text, 'failed'::text, 'cancelled'::text])))
);


--
-- Name: production_plan_items; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.production_plan_items (
    id uuid NOT NULL,
    production_plan_id uuid NOT NULL,
    drop_term_variant_id uuid NOT NULL,
    quantity integer NOT NULL,
    minimum_decision text NOT NULL,
    source_price integer NOT NULL,
    source_required_advance integer NOT NULL,
    CONSTRAINT production_plan_items_minimum_decision_check CHECK ((minimum_decision = ANY (ARRAY['met'::text, 'approved_below_minimum'::text]))),
    CONSTRAINT production_plan_items_quantity_check CHECK ((quantity >= 0)),
    CONSTRAINT production_plan_items_source_price_check CHECK ((source_price >= 0)),
    CONSTRAINT production_plan_items_source_required_advance_check CHECK ((source_required_advance >= 0))
);


--
-- Name: production_plans; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.production_plans (
    id uuid NOT NULL,
    drop_id uuid NOT NULL,
    term_version_id uuid NOT NULL,
    version integer NOT NULL,
    status text NOT NULL,
    reason text,
    actor_id uuid,
    idempotency_key text NOT NULL,
    request_hash text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT production_plans_status_check CHECK ((status = ANY (ARRAY['active'::text, 'superseded'::text]))),
    CONSTRAINT production_plans_version_check CHECK ((version > 0))
);


--
-- Name: production_shortages; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.production_shortages (
    id uuid NOT NULL,
    production_batch_item_id uuid NOT NULL,
    production_plan_item_id uuid NOT NULL,
    quantity integer NOT NULL,
    resolved_quantity integer DEFAULT 0 NOT NULL,
    status text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    resolved_at timestamp with time zone,
    CONSTRAINT production_shortages_check CHECK (((resolved_quantity >= 0) AND (resolved_quantity <= quantity))),
    CONSTRAINT production_shortages_quantity_check CHECK ((quantity > 0)),
    CONSTRAINT production_shortages_status_check CHECK ((status = ANY (ARRAY['open'::text, 'resolved'::text, 'cancelled'::text])))
);


--
-- Name: production_substitution_decisions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.production_substitution_decisions (
    id uuid NOT NULL,
    substitution_id uuid NOT NULL,
    idempotency_key text NOT NULL,
    request_hash text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    decision text NOT NULL,
    contact_evidence text NOT NULL,
    reason text NOT NULL,
    actor_type text NOT NULL,
    actor_id uuid,
    CONSTRAINT production_substitution_decisions_actor_type_check CHECK ((actor_type = ANY (ARRAY['customer'::text, 'admin'::text, 'system'::text]))),
    CONSTRAINT production_substitution_decisions_decision_check CHECK ((decision = ANY (ARRAY['accepted'::text, 'wait_replacement'::text, 'cancelled'::text])))
);


--
-- Name: production_substitutions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.production_substitutions (
    id uuid NOT NULL,
    production_allocation_id uuid NOT NULL,
    replacement_variant_id uuid,
    quantity integer NOT NULL,
    decision text NOT NULL,
    price_adjustment integer DEFAULT 0 NOT NULL,
    contact_evidence text NOT NULL,
    reason text NOT NULL,
    deadline timestamp with time zone NOT NULL,
    idempotency_key text NOT NULL,
    request_hash text NOT NULL,
    decided_by uuid,
    decided_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT production_substitutions_decision_check CHECK ((decision = ANY (ARRAY['pending'::text, 'accepted'::text, 'wait_replacement'::text, 'cancelled'::text, 'expired'::text]))),
    CONSTRAINT production_substitutions_quantity_check CHECK ((quantity > 0))
);


--
-- Name: products; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.products (
    id uuid NOT NULL,
    category_id uuid NOT NULL,
    name text NOT NULL,
    slug text NOT NULL,
    description text,
    base_price integer NOT NULL,
    status text DEFAULT 'draft'::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    is_featured boolean DEFAULT false NOT NULL,
    product_code text,
    short_description text,
    long_description text,
    fabric text,
    gsm integer,
    fit text,
    print_method text,
    care_instructions text,
    country_of_origin text,
    selling_mode text DEFAULT 'unavailable'::text NOT NULL,
    CONSTRAINT products_base_price_check CHECK ((base_price >= 0)),
    CONSTRAINT products_gsm_check CHECK (((gsm IS NULL) OR (gsm > 0))),
    CONSTRAINT products_selling_mode_check CHECK ((selling_mode = ANY (ARRAY['ready_stock'::text, 'preorder'::text, 'unavailable'::text])))
);


--
-- Name: refund_obligations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.refund_obligations (
    id uuid NOT NULL,
    order_id uuid NOT NULL,
    source_type text NOT NULL,
    source_id uuid NOT NULL,
    amount integer NOT NULL,
    settled_amount integer DEFAULT 0 NOT NULL,
    status text NOT NULL,
    reason text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT refund_obligations_amount_check CHECK ((amount > 0)),
    CONSTRAINT refund_obligations_check CHECK (((settled_amount >= 0) AND (settled_amount <= amount))),
    CONSTRAINT refund_obligations_status_check CHECK ((status = ANY (ARRAY['due'::text, 'partially_settled'::text, 'settled'::text, 'waived'::text])))
);


--
-- Name: return_items; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.return_items (
    id uuid NOT NULL,
    return_id uuid NOT NULL,
    order_item_id uuid NOT NULL,
    quantity integer NOT NULL,
    disposition text,
    refund_amount integer DEFAULT 0 NOT NULL,
    CONSTRAINT return_items_disposition_check CHECK ((disposition = ANY (ARRAY['sellable'::text, 'damaged'::text, 'rejected'::text]))),
    CONSTRAINT return_items_quantity_check CHECK ((quantity > 0)),
    CONSTRAINT return_items_refund_amount_check CHECK ((refund_amount >= 0))
);


--
-- Name: returns; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.returns (
    id uuid NOT NULL,
    order_id uuid NOT NULL,
    status text NOT NULL,
    actor_type text NOT NULL,
    actor_id uuid,
    reason text,
    idempotency_key text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    request_hash text DEFAULT ''::text NOT NULL,
    replacement_order_id uuid,
    CONSTRAINT returns_actor_type_check CHECK ((actor_type = ANY (ARRAY['customer'::text, 'admin'::text, 'system'::text, 'courier'::text]))),
    CONSTRAINT returns_status_check CHECK ((status = ANY (ARRAY['requested'::text, 'received'::text, 'inspected'::text, 'rejected'::text])))
);


--
-- Name: service_reviews; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.service_reviews (
    id uuid NOT NULL,
    customer_id uuid NOT NULL,
    customer_name text NOT NULL,
    location text,
    rating integer NOT NULL,
    comment text NOT NULL,
    status text DEFAULT 'pending'::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT service_reviews_rating_check CHECK (((rating >= 1) AND (rating <= 5)))
);


--
-- Name: stock_reservations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.stock_reservations (
    id uuid NOT NULL,
    order_item_id uuid NOT NULL,
    variant_id uuid NOT NULL,
    location_id uuid NOT NULL,
    quantity integer NOT NULL,
    state text NOT NULL,
    idempotency_key text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    released_at timestamp with time zone,
    consumed_at timestamp with time zone,
    CONSTRAINT stock_reservations_quantity_check CHECK ((quantity > 0)),
    CONSTRAINT stock_reservations_state_check CHECK ((state = ANY (ARRAY['active'::text, 'released'::text, 'consumed'::text])))
);


--
-- Name: storefront_collection_products; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.storefront_collection_products (
    collection_id uuid NOT NULL,
    product_id uuid NOT NULL,
    sort_order integer DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT storefront_collection_products_sort_order_check CHECK ((sort_order >= 0))
);


--
-- Name: storefront_collections; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.storefront_collections (
    id uuid NOT NULL,
    name text NOT NULL,
    slug text NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    status text DEFAULT 'draft'::text NOT NULL,
    starts_at timestamp with time zone,
    ends_at timestamp with time zone,
    published_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT storefront_collections_check CHECK (((ends_at IS NULL) OR (starts_at IS NULL) OR (ends_at > starts_at))),
    CONSTRAINT storefront_collections_name_check CHECK ((length(btrim(name)) > 0)),
    CONSTRAINT storefront_collections_slug_check CHECK ((length(btrim(slug)) > 0)),
    CONSTRAINT storefront_collections_status_check CHECK ((status = ANY (ARRAY['draft'::text, 'active'::text, 'archived'::text])))
);


--
-- Name: users; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.users (
    id uuid NOT NULL,
    name text NOT NULL,
    email text NOT NULL,
    password_hash text NOT NULL,
    role text NOT NULL,
    status text DEFAULT 'active'::text NOT NULL,
    last_login_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    auth_version bigint DEFAULT 1 NOT NULL,
    CONSTRAINT users_auth_version_check CHECK ((auth_version > 0))
);


--
-- Name: variant_option_values; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.variant_option_values (
    variant_id uuid NOT NULL,
    option_value_id uuid NOT NULL
);


--
-- Name: vendors; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.vendors (
    id uuid NOT NULL,
    code text NOT NULL,
    name text NOT NULL,
    contact_name text,
    phone text,
    email text,
    notes text,
    active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: admin_permissions admin_permissions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.admin_permissions
    ADD CONSTRAINT admin_permissions_pkey PRIMARY KEY (user_id, permission);


--
-- Name: business_profiles business_profiles_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.business_profiles
    ADD CONSTRAINT business_profiles_pkey PRIMARY KEY (id);


--
-- Name: categories categories_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.categories
    ADD CONSTRAINT categories_pkey PRIMARY KEY (id);


--
-- Name: categories categories_slug_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.categories
    ADD CONSTRAINT categories_slug_key UNIQUE (slug);


--
-- Name: coupon_drop_scopes coupon_drop_scopes_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coupon_drop_scopes
    ADD CONSTRAINT coupon_drop_scopes_pkey PRIMARY KEY (coupon_id, drop_id);


--
-- Name: coupon_product_scopes coupon_product_scopes_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coupon_product_scopes
    ADD CONSTRAINT coupon_product_scopes_pkey PRIMARY KEY (coupon_id, product_id);


--
-- Name: coupon_redemptions coupon_redemptions_coupon_id_customer_id_order_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coupon_redemptions
    ADD CONSTRAINT coupon_redemptions_coupon_id_customer_id_order_id_key UNIQUE (coupon_id, customer_id, order_id);


--
-- Name: coupon_redemptions coupon_redemptions_order_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coupon_redemptions
    ADD CONSTRAINT coupon_redemptions_order_id_key UNIQUE (order_id);


--
-- Name: coupon_redemptions coupon_redemptions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coupon_redemptions
    ADD CONSTRAINT coupon_redemptions_pkey PRIMARY KEY (id);


--
-- Name: coupons coupons_code_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coupons
    ADD CONSTRAINT coupons_code_key UNIQUE (code);


--
-- Name: coupons coupons_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coupons
    ADD CONSTRAINT coupons_pkey PRIMARY KEY (id);


--
-- Name: courier_events courier_events_deduplication_hash_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.courier_events
    ADD CONSTRAINT courier_events_deduplication_hash_key UNIQUE (deduplication_hash);


--
-- Name: courier_events courier_events_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.courier_events
    ADD CONSTRAINT courier_events_pkey PRIMARY KEY (id);


--
-- Name: courier_tokens courier_tokens_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.courier_tokens
    ADD CONSTRAINT courier_tokens_pkey PRIMARY KEY (provider);


--
-- Name: customer_notices customer_notices_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.customer_notices
    ADD CONSTRAINT customer_notices_pkey PRIMARY KEY (id);


--
-- Name: customer_otps customer_otps_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.customer_otps
    ADD CONSTRAINT customer_otps_pkey PRIMARY KEY (id);


--
-- Name: customers customers_phone_normalized_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.customers
    ADD CONSTRAINT customers_phone_normalized_key UNIQUE (phone_normalized);


--
-- Name: customers customers_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.customers
    ADD CONSTRAINT customers_pkey PRIMARY KEY (id);


--
-- Name: deliveries deliveries_order_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.deliveries
    ADD CONSTRAINT deliveries_order_id_key UNIQUE (order_id);


--
-- Name: deliveries deliveries_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.deliveries
    ADD CONSTRAINT deliveries_pkey PRIMARY KEY (id);


--
-- Name: delivery_attempts delivery_attempts_delivery_id_attempt_number_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.delivery_attempts
    ADD CONSTRAINT delivery_attempts_delivery_id_attempt_number_key UNIQUE (delivery_id, attempt_number);


--
-- Name: delivery_attempts delivery_attempts_idempotency_key_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.delivery_attempts
    ADD CONSTRAINT delivery_attempts_idempotency_key_key UNIQUE (idempotency_key);


--
-- Name: delivery_attempts delivery_attempts_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.delivery_attempts
    ADD CONSTRAINT delivery_attempts_pkey PRIMARY KEY (id);


--
-- Name: drop_products drop_products_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.drop_products
    ADD CONSTRAINT drop_products_pkey PRIMARY KEY (id);


--
-- Name: drop_term_products drop_term_products_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.drop_term_products
    ADD CONSTRAINT drop_term_products_pkey PRIMARY KEY (id);


--
-- Name: drop_term_products drop_term_products_term_version_id_product_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.drop_term_products
    ADD CONSTRAINT drop_term_products_term_version_id_product_id_key UNIQUE (term_version_id, product_id);


--
-- Name: drop_term_variants drop_term_variants_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.drop_term_variants
    ADD CONSTRAINT drop_term_variants_pkey PRIMARY KEY (id);


--
-- Name: drop_term_variants drop_term_variants_term_product_id_variant_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.drop_term_variants
    ADD CONSTRAINT drop_term_variants_term_product_id_variant_id_key UNIQUE (term_product_id, variant_id);


--
-- Name: drop_term_versions drop_term_versions_drop_id_version_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.drop_term_versions
    ADD CONSTRAINT drop_term_versions_drop_id_version_key UNIQUE (drop_id, version);


--
-- Name: drop_term_versions drop_term_versions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.drop_term_versions
    ADD CONSTRAINT drop_term_versions_pkey PRIMARY KEY (id);


--
-- Name: drop_variants drop_variants_drop_product_id_variant_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.drop_variants
    ADD CONSTRAINT drop_variants_drop_product_id_variant_id_key UNIQUE (drop_product_id, variant_id);


--
-- Name: drop_variants drop_variants_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.drop_variants
    ADD CONSTRAINT drop_variants_pkey PRIMARY KEY (id);


--
-- Name: drops drops_code_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.drops
    ADD CONSTRAINT drops_code_key UNIQUE (code);


--
-- Name: drops drops_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.drops
    ADD CONSTRAINT drops_pkey PRIMARY KEY (id);


--
-- Name: drops drops_slug_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.drops
    ADD CONSTRAINT drops_slug_key UNIQUE (slug);


--
-- Name: financial_document_counters financial_document_counters_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.financial_document_counters
    ADD CONSTRAINT financial_document_counters_pkey PRIMARY KEY (document_type, document_year);


--
-- Name: financial_document_events financial_document_events_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.financial_document_events
    ADD CONSTRAINT financial_document_events_pkey PRIMARY KEY (id);


--
-- Name: financial_documents financial_documents_document_number_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.financial_documents
    ADD CONSTRAINT financial_documents_document_number_key UNIQUE (document_number);


--
-- Name: financial_documents financial_documents_idempotency_key_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.financial_documents
    ADD CONSTRAINT financial_documents_idempotency_key_key UNIQUE (idempotency_key);


--
-- Name: financial_documents financial_documents_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.financial_documents
    ADD CONSTRAINT financial_documents_pkey PRIMARY KEY (id);


--
-- Name: hero_slides hero_slides_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hero_slides
    ADD CONSTRAINT hero_slides_pkey PRIMARY KEY (id);


--
-- Name: homepage_sections homepage_sections_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.homepage_sections
    ADD CONSTRAINT homepage_sections_pkey PRIMARY KEY (id);


--
-- Name: idempotency_records idempotency_records_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.idempotency_records
    ADD CONSTRAINT idempotency_records_pkey PRIMARY KEY (key);


--
-- Name: inventory_balances inventory_balances_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.inventory_balances
    ADD CONSTRAINT inventory_balances_pkey PRIMARY KEY (variant_id, location_id);


--
-- Name: inventory_locations inventory_locations_code_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.inventory_locations
    ADD CONSTRAINT inventory_locations_code_key UNIQUE (code);


--
-- Name: inventory_locations inventory_locations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.inventory_locations
    ADD CONSTRAINT inventory_locations_pkey PRIMARY KEY (id);


--
-- Name: inventory_movements inventory_movements_idempotency_key_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.inventory_movements
    ADD CONSTRAINT inventory_movements_idempotency_key_key UNIQUE (idempotency_key);


--
-- Name: inventory_movements inventory_movements_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.inventory_movements
    ADD CONSTRAINT inventory_movements_pkey PRIMARY KEY (id);


--
-- Name: lifecycle_transitions lifecycle_transitions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lifecycle_transitions
    ADD CONSTRAINT lifecycle_transitions_pkey PRIMARY KEY (id);


--
-- Name: manual_payment_methods manual_payment_methods_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.manual_payment_methods
    ADD CONSTRAINT manual_payment_methods_pkey PRIMARY KEY (method);


--
-- Name: order_items order_items_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.order_items
    ADD CONSTRAINT order_items_pkey PRIMARY KEY (id);


--
-- Name: order_number_counters order_number_counters_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.order_number_counters
    ADD CONSTRAINT order_number_counters_pkey PRIMARY KEY (order_date);


--
-- Name: orders orders_order_number_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.orders
    ADD CONSTRAINT orders_order_number_key UNIQUE (order_number);


--
-- Name: orders orders_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.orders
    ADD CONSTRAINT orders_pkey PRIMARY KEY (id);


--
-- Name: outbox_events outbox_events_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.outbox_events
    ADD CONSTRAINT outbox_events_pkey PRIMARY KEY (id);


--
-- Name: payment_attempt_commands payment_attempt_commands_idempotency_key_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.payment_attempt_commands
    ADD CONSTRAINT payment_attempt_commands_idempotency_key_key UNIQUE (idempotency_key);


--
-- Name: payment_attempt_commands payment_attempt_commands_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.payment_attempt_commands
    ADD CONSTRAINT payment_attempt_commands_pkey PRIMARY KEY (id);


--
-- Name: payment_attempts payment_attempts_idempotency_key_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.payment_attempts
    ADD CONSTRAINT payment_attempts_idempotency_key_key UNIQUE (idempotency_key);


--
-- Name: payment_attempts payment_attempts_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.payment_attempts
    ADD CONSTRAINT payment_attempts_pkey PRIMARY KEY (id);


--
-- Name: payment_attempts payment_attempts_verified_payment_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.payment_attempts
    ADD CONSTRAINT payment_attempts_verified_payment_id_key UNIQUE (verified_payment_id);


--
-- Name: payments payments_idempotency_key_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.payments
    ADD CONSTRAINT payments_idempotency_key_key UNIQUE (idempotency_key);


--
-- Name: payments payments_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.payments
    ADD CONSTRAINT payments_pkey PRIMARY KEY (id);


--
-- Name: preorder_cancellation_requests preorder_cancellation_requests_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.preorder_cancellation_requests
    ADD CONSTRAINT preorder_cancellation_requests_pkey PRIMARY KEY (id);


--
-- Name: preorder_line_cancellations preorder_line_cancellations_idempotency_key_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.preorder_line_cancellations
    ADD CONSTRAINT preorder_line_cancellations_idempotency_key_key UNIQUE (idempotency_key);


--
-- Name: preorder_line_cancellations preorder_line_cancellations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.preorder_line_cancellations
    ADD CONSTRAINT preorder_line_cancellations_pkey PRIMARY KEY (id);


--
-- Name: product_content_sections product_content_sections_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_content_sections
    ADD CONSTRAINT product_content_sections_pkey PRIMARY KEY (id);


--
-- Name: product_images product_images_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_images
    ADD CONSTRAINT product_images_pkey PRIMARY KEY (id);


--
-- Name: product_option_values product_option_values_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_option_values
    ADD CONSTRAINT product_option_values_pkey PRIMARY KEY (id);


--
-- Name: product_option_values product_option_values_product_option_id_label_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_option_values
    ADD CONSTRAINT product_option_values_product_option_id_label_key UNIQUE (product_option_id, label);


--
-- Name: product_options product_options_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_options
    ADD CONSTRAINT product_options_pkey PRIMARY KEY (id);


--
-- Name: product_options product_options_product_id_name_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_options
    ADD CONSTRAINT product_options_product_id_name_key UNIQUE (product_id, name);


--
-- Name: product_reviews product_reviews_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_reviews
    ADD CONSTRAINT product_reviews_pkey PRIMARY KEY (id);


--
-- Name: product_sales product_sales_no_overlapping_product_windows; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_sales
    ADD CONSTRAINT product_sales_no_overlapping_product_windows EXCLUDE USING gist (product_id WITH =, tstzrange(starts_at, ends_at, '[)'::text) WITH &&) WHERE ((active AND (variant_id IS NULL)));


--
-- Name: product_sales product_sales_no_overlapping_variant_windows; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_sales
    ADD CONSTRAINT product_sales_no_overlapping_variant_windows EXCLUDE USING gist (variant_id WITH =, tstzrange(starts_at, ends_at, '[)'::text) WITH &&) WHERE ((active AND (variant_id IS NOT NULL)));


--
-- Name: product_sales product_sales_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_sales
    ADD CONSTRAINT product_sales_pkey PRIMARY KEY (id);


--
-- Name: product_variants product_variants_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_variants
    ADD CONSTRAINT product_variants_pkey PRIMARY KEY (id);


--
-- Name: production_allocations production_allocations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_allocations
    ADD CONSTRAINT production_allocations_pkey PRIMARY KEY (id);


--
-- Name: production_allocations production_allocations_production_plan_item_id_order_item_i_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_allocations
    ADD CONSTRAINT production_allocations_production_plan_item_id_order_item_i_key UNIQUE (production_plan_item_id, order_item_id);


--
-- Name: production_batch_commands production_batch_commands_idempotency_key_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_batch_commands
    ADD CONSTRAINT production_batch_commands_idempotency_key_key UNIQUE (idempotency_key);


--
-- Name: production_batch_commands production_batch_commands_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_batch_commands
    ADD CONSTRAINT production_batch_commands_pkey PRIMARY KEY (id);


--
-- Name: production_batch_items production_batch_items_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_batch_items
    ADD CONSTRAINT production_batch_items_pkey PRIMARY KEY (id);


--
-- Name: production_batch_items production_batch_items_production_batch_id_production_plan__key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_batch_items
    ADD CONSTRAINT production_batch_items_production_batch_id_production_plan__key UNIQUE (production_batch_id, production_plan_item_id);


--
-- Name: production_batches production_batches_batch_number_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_batches
    ADD CONSTRAINT production_batches_batch_number_key UNIQUE (batch_number);


--
-- Name: production_batches production_batches_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_batches
    ADD CONSTRAINT production_batches_pkey PRIMARY KEY (id);


--
-- Name: production_plan_items production_plan_items_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_plan_items
    ADD CONSTRAINT production_plan_items_pkey PRIMARY KEY (id);


--
-- Name: production_plan_items production_plan_items_production_plan_id_drop_term_variant__key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_plan_items
    ADD CONSTRAINT production_plan_items_production_plan_id_drop_term_variant__key UNIQUE (production_plan_id, drop_term_variant_id);


--
-- Name: production_plans production_plans_drop_id_version_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_plans
    ADD CONSTRAINT production_plans_drop_id_version_key UNIQUE (drop_id, version);


--
-- Name: production_plans production_plans_idempotency_key_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_plans
    ADD CONSTRAINT production_plans_idempotency_key_key UNIQUE (idempotency_key);


--
-- Name: production_plans production_plans_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_plans
    ADD CONSTRAINT production_plans_pkey PRIMARY KEY (id);


--
-- Name: production_shortages production_shortages_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_shortages
    ADD CONSTRAINT production_shortages_pkey PRIMARY KEY (id);


--
-- Name: production_shortages production_shortages_production_batch_item_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_shortages
    ADD CONSTRAINT production_shortages_production_batch_item_id_key UNIQUE (production_batch_item_id);


--
-- Name: production_substitution_decisions production_substitution_decisions_idempotency_key_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_substitution_decisions
    ADD CONSTRAINT production_substitution_decisions_idempotency_key_key UNIQUE (idempotency_key);


--
-- Name: production_substitution_decisions production_substitution_decisions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_substitution_decisions
    ADD CONSTRAINT production_substitution_decisions_pkey PRIMARY KEY (id);


--
-- Name: production_substitutions production_substitutions_idempotency_key_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_substitutions
    ADD CONSTRAINT production_substitutions_idempotency_key_key UNIQUE (idempotency_key);


--
-- Name: production_substitutions production_substitutions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_substitutions
    ADD CONSTRAINT production_substitutions_pkey PRIMARY KEY (id);


--
-- Name: products products_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.products
    ADD CONSTRAINT products_pkey PRIMARY KEY (id);


--
-- Name: products products_slug_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.products
    ADD CONSTRAINT products_slug_key UNIQUE (slug);


--
-- Name: refund_obligations refund_obligations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.refund_obligations
    ADD CONSTRAINT refund_obligations_pkey PRIMARY KEY (id);


--
-- Name: refund_obligations refund_obligations_source_type_source_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.refund_obligations
    ADD CONSTRAINT refund_obligations_source_type_source_id_key UNIQUE (source_type, source_id);


--
-- Name: return_items return_items_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.return_items
    ADD CONSTRAINT return_items_pkey PRIMARY KEY (id);


--
-- Name: return_items return_items_return_id_order_item_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.return_items
    ADD CONSTRAINT return_items_return_id_order_item_id_key UNIQUE (return_id, order_item_id);


--
-- Name: returns returns_idempotency_key_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.returns
    ADD CONSTRAINT returns_idempotency_key_key UNIQUE (idempotency_key);


--
-- Name: returns returns_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.returns
    ADD CONSTRAINT returns_pkey PRIMARY KEY (id);


--
-- Name: returns returns_replacement_order_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.returns
    ADD CONSTRAINT returns_replacement_order_id_key UNIQUE (replacement_order_id);


--
-- Name: service_reviews service_reviews_customer_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.service_reviews
    ADD CONSTRAINT service_reviews_customer_id_key UNIQUE (customer_id);


--
-- Name: service_reviews service_reviews_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.service_reviews
    ADD CONSTRAINT service_reviews_pkey PRIMARY KEY (id);


--
-- Name: stock_reservations stock_reservations_idempotency_key_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.stock_reservations
    ADD CONSTRAINT stock_reservations_idempotency_key_key UNIQUE (idempotency_key);


--
-- Name: stock_reservations stock_reservations_order_item_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.stock_reservations
    ADD CONSTRAINT stock_reservations_order_item_id_key UNIQUE (order_item_id);


--
-- Name: stock_reservations stock_reservations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.stock_reservations
    ADD CONSTRAINT stock_reservations_pkey PRIMARY KEY (id);


--
-- Name: storefront_collection_products storefront_collection_products_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.storefront_collection_products
    ADD CONSTRAINT storefront_collection_products_pkey PRIMARY KEY (collection_id, product_id);


--
-- Name: storefront_collections storefront_collections_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.storefront_collections
    ADD CONSTRAINT storefront_collections_pkey PRIMARY KEY (id);


--
-- Name: storefront_collections storefront_collections_slug_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.storefront_collections
    ADD CONSTRAINT storefront_collections_slug_key UNIQUE (slug);


--
-- Name: product_reviews uq_product_reviews_product_customer; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_reviews
    ADD CONSTRAINT uq_product_reviews_product_customer UNIQUE (product_id, customer_id);


--
-- Name: users users_email_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_email_key UNIQUE (email);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- Name: variant_option_values variant_option_values_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.variant_option_values
    ADD CONSTRAINT variant_option_values_pkey PRIMARY KEY (variant_id, option_value_id);


--
-- Name: vendors vendors_code_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.vendors
    ADD CONSTRAINT vendors_code_key UNIQUE (code);


--
-- Name: vendors vendors_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.vendors
    ADD CONSTRAINT vendors_pkey PRIMARY KEY (id);


--
-- Name: business_profiles_singleton; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX business_profiles_singleton ON public.business_profiles USING btree ((true));


--
-- Name: courier_events_delivery_timeline; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX courier_events_delivery_timeline ON public.courier_events USING btree (delivery_id, COALESCE(provider_timestamp, created_at), created_at);


--
-- Name: courier_events_pending; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX courier_events_pending ON public.courier_events USING btree (processing_state) WHERE (processing_state = 'pending'::text);


--
-- Name: deliveries_booking_key_unique; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX deliveries_booking_key_unique ON public.deliveries USING btree (booking_idempotency_key) WHERE (booking_idempotency_key IS NOT NULL);


--
-- Name: deliveries_provider_consignment_unique; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX deliveries_provider_consignment_unique ON public.deliveries USING btree (provider, consignment_id) WHERE ((provider IS NOT NULL) AND (consignment_id IS NOT NULL));


--
-- Name: financial_document_events_document; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX financial_document_events_document ON public.financial_document_events USING btree (document_id, occurred_at, id);


--
-- Name: financial_documents_one_invoice_per_order; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX financial_documents_one_invoice_per_order ON public.financial_documents USING btree (order_id) WHERE (document_type = 'invoice'::text);


--
-- Name: financial_documents_one_receipt_per_payment; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX financial_documents_one_receipt_per_payment ON public.financial_documents USING btree (payment_id) WHERE ((payment_id IS NOT NULL) AND (document_type = ANY (ARRAY['receipt'::text, 'refund_receipt'::text])));


--
-- Name: financial_documents_order_issued; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX financial_documents_order_issued ON public.financial_documents USING btree (order_id, issued_at, id);


--
-- Name: financial_documents_parent; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX financial_documents_parent ON public.financial_documents USING btree (parent_document_id) WHERE (parent_document_id IS NOT NULL);


--
-- Name: idx_categories_deleted_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_categories_deleted_at ON public.categories USING btree (deleted_at);


--
-- Name: idx_categories_image_object_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_categories_image_object_key ON public.categories USING btree (image_object_key) WHERE ((image_object_key IS NOT NULL) AND (image_object_key <> ''::text));


--
-- Name: idx_categories_parent; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_categories_parent ON public.categories USING btree (parent_category_id);


--
-- Name: idx_categories_slug; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_categories_slug ON public.categories USING btree (slug);


--
-- Name: idx_categories_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_categories_status ON public.categories USING btree (status);


--
-- Name: idx_coupon_redemptions_customer; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_coupon_redemptions_customer ON public.coupon_redemptions USING btree (coupon_id, customer_id);


--
-- Name: idx_coupons_active_window; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_coupons_active_window ON public.coupons USING btree (active, starts_at, ends_at);


--
-- Name: idx_customer_notice_event_destination; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_customer_notice_event_destination ON public.customer_notices USING btree (outbox_event_id, channel, destination);


--
-- Name: idx_customer_notices_due; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_customer_notices_due ON public.customer_notices USING btree (next_attempt_at) WHERE (status = ANY (ARRAY['pending'::text, 'failed'::text]));


--
-- Name: idx_customer_otps_expires_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_customer_otps_expires_at ON public.customer_otps USING btree (expires_at);


--
-- Name: idx_customer_otps_phone_normalized; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_customer_otps_phone_normalized ON public.customer_otps USING btree (phone_normalized);


--
-- Name: idx_customers_phone_normalized; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_customers_phone_normalized ON public.customers USING btree (phone_normalized);


--
-- Name: idx_delivery_attempts_order; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_delivery_attempts_order ON public.delivery_attempts USING btree (order_id, created_at DESC);


--
-- Name: idx_delivery_attempts_pending; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_delivery_attempts_pending ON public.delivery_attempts USING btree (status) WHERE (status = 'in_transit'::text);


--
-- Name: idx_drop_products_drop_product; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_drop_products_drop_product ON public.drop_products USING btree (drop_id, product_id);


--
-- Name: idx_drop_products_product_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_drop_products_product_id ON public.drop_products USING btree (product_id);


--
-- Name: idx_drop_term_products_product; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_drop_term_products_product ON public.drop_term_products USING btree (product_id);


--
-- Name: idx_drop_term_variants_variant; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_drop_term_variants_variant ON public.drop_term_variants USING btree (variant_id);


--
-- Name: idx_drop_term_versions_current; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_drop_term_versions_current ON public.drop_term_versions USING btree (drop_id) WHERE (state = ANY (ARRAY['scheduled'::text, 'active'::text]));


--
-- Name: idx_drop_variants_variant_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_drop_variants_variant_id ON public.drop_variants USING btree (variant_id);


--
-- Name: idx_drops_closes_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_drops_closes_at ON public.drops USING btree (closes_at);


--
-- Name: idx_drops_starts_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_drops_starts_at ON public.drops USING btree (starts_at);


--
-- Name: idx_drops_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_drops_status ON public.drops USING btree (status);


--
-- Name: idx_drops_window_worker; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_drops_window_worker ON public.drops USING btree (status, starts_at, closes_at);


--
-- Name: idx_hero_slides_desktop_object_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_hero_slides_desktop_object_key ON public.hero_slides USING btree (desktop_object_key) WHERE ((desktop_object_key IS NOT NULL) AND (desktop_object_key <> ''::text));


--
-- Name: idx_hero_slides_mobile_object_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_hero_slides_mobile_object_key ON public.hero_slides USING btree (mobile_object_key) WHERE ((mobile_object_key IS NOT NULL) AND (mobile_object_key <> ''::text));


--
-- Name: idx_hero_slides_public_order; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_hero_slides_public_order ON public.hero_slides USING btree (status, sort_order, created_at) WHERE (deleted_at IS NULL);


--
-- Name: idx_homepage_sections_builtin_kind; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_homepage_sections_builtin_kind ON public.homepage_sections USING btree (kind) WHERE (kind <> 'curated_collection'::text);


--
-- Name: idx_homepage_sections_collection; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_homepage_sections_collection ON public.homepage_sections USING btree (collection_id) WHERE (collection_id IS NOT NULL);


--
-- Name: idx_homepage_sections_order; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_homepage_sections_order ON public.homepage_sections USING btree (sort_order, created_at);


--
-- Name: idx_lifecycle_transitions_idempotency; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_lifecycle_transitions_idempotency ON public.lifecycle_transitions USING btree (idempotency_key) WHERE (idempotency_key IS NOT NULL);


--
-- Name: idx_order_items_drop_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_order_items_drop_id ON public.order_items USING btree (drop_id);


--
-- Name: idx_order_items_fulfillment_type; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_order_items_fulfillment_type ON public.order_items USING btree (fulfillment_type);


--
-- Name: idx_order_items_order_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_order_items_order_id ON public.order_items USING btree (order_id);


--
-- Name: idx_order_items_product_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_order_items_product_id ON public.order_items USING btree (product_id);


--
-- Name: idx_order_items_variant_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_order_items_variant_id ON public.order_items USING btree (variant_id);


--
-- Name: idx_orders_coupon_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_orders_coupon_id ON public.orders USING btree (coupon_id);


--
-- Name: idx_orders_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_orders_created_at ON public.orders USING btree (created_at);


--
-- Name: idx_orders_customer_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_orders_customer_id ON public.orders USING btree (customer_id);


--
-- Name: idx_orders_customer_phone_normalized; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_orders_customer_phone_normalized ON public.orders USING btree (customer_phone_normalized);


--
-- Name: idx_orders_delivery_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_orders_delivery_status ON public.orders USING btree (delivery_status);


--
-- Name: idx_orders_delivery_zone; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_orders_delivery_zone ON public.orders USING btree (delivery_zone);


--
-- Name: idx_orders_order_number; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_orders_order_number ON public.orders USING btree (order_number);


--
-- Name: idx_orders_order_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_orders_order_status ON public.orders USING btree (order_status);


--
-- Name: idx_orders_payment_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_orders_payment_status ON public.orders USING btree (payment_status);


--
-- Name: idx_outbox_unprocessed; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_outbox_unprocessed ON public.outbox_events USING btree (occurred_at) WHERE (processed_at IS NULL);


--
-- Name: idx_payment_attempt_commands_attempt; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_payment_attempt_commands_attempt ON public.payment_attempt_commands USING btree (payment_attempt_id, created_at DESC);


--
-- Name: idx_payment_attempt_replacement; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_payment_attempt_replacement ON public.payment_attempts USING btree (replaces_attempt_id) WHERE (replaces_attempt_id IS NOT NULL);


--
-- Name: idx_payment_attempts_external_reference; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_payment_attempts_external_reference ON public.payment_attempts USING btree (method, external_reference) WHERE ((external_reference IS NOT NULL) AND (external_reference <> ''::text));


--
-- Name: idx_payment_attempts_order; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_payment_attempts_order ON public.payment_attempts USING btree (order_id, created_at DESC);


--
-- Name: idx_payment_attempts_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_payment_attempts_status ON public.payment_attempts USING btree (status, created_at DESC);


--
-- Name: idx_preorder_cancellation_request_pending; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_preorder_cancellation_request_pending ON public.preorder_cancellation_requests USING btree (order_id) WHERE (status = 'pending'::text);


--
-- Name: idx_product_content_sections_product_sort; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_product_content_sections_product_sort ON public.product_content_sections USING btree (product_id, sort_order, created_at);


--
-- Name: idx_product_images_active_object_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_product_images_active_object_key ON public.product_images USING btree (object_key) WHERE (deleted_at IS NULL);


--
-- Name: idx_product_images_deleted_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_product_images_deleted_at ON public.product_images USING btree (deleted_at);


--
-- Name: idx_product_images_one_primary; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_product_images_one_primary ON public.product_images USING btree (product_id) WHERE ((is_primary = true) AND (deleted_at IS NULL));


--
-- Name: idx_product_images_product_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_product_images_product_id ON public.product_images USING btree (product_id);


--
-- Name: idx_product_images_product_sort; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_product_images_product_sort ON public.product_images USING btree (product_id, sort_order);


--
-- Name: idx_product_reviews_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_product_reviews_created_at ON public.product_reviews USING btree (created_at);


--
-- Name: idx_product_reviews_customer_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_product_reviews_customer_id ON public.product_reviews USING btree (customer_id);


--
-- Name: idx_product_reviews_product_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_product_reviews_product_id ON public.product_reviews USING btree (product_id);


--
-- Name: idx_product_reviews_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_product_reviews_status ON public.product_reviews USING btree (status);


--
-- Name: idx_product_sales_product_window; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_product_sales_product_window ON public.product_sales USING btree (product_id, active, starts_at, ends_at);


--
-- Name: idx_product_sales_variant_window; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_product_sales_variant_window ON public.product_sales USING btree (variant_id, active, starts_at, ends_at) WHERE (variant_id IS NOT NULL);


--
-- Name: idx_product_variants_active; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_product_variants_active ON public.product_variants USING btree (active);


--
-- Name: idx_product_variants_combination; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_product_variants_combination ON public.product_variants USING btree (product_id, combination_key) WHERE (combination_key IS NOT NULL);


--
-- Name: idx_product_variants_product_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_product_variants_product_id ON public.product_variants USING btree (product_id);


--
-- Name: idx_product_variants_product_id_id; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_product_variants_product_id_id ON public.product_variants USING btree (product_id, id);


--
-- Name: idx_product_variants_sku; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_product_variants_sku ON public.product_variants USING btree (sku) WHERE (sku IS NOT NULL);


--
-- Name: idx_production_plans_active; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_production_plans_active ON public.production_plans USING btree (drop_id) WHERE (status = 'active'::text);


--
-- Name: idx_production_shortages_open; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_production_shortages_open ON public.production_shortages USING btree (production_plan_item_id, created_at) WHERE (status = 'open'::text);


--
-- Name: idx_products_active_featured_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_products_active_featured_created_at ON public.products USING btree (is_featured, created_at DESC) WHERE (status = 'active'::text);


--
-- Name: idx_products_category_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_products_category_id ON public.products USING btree (category_id);


--
-- Name: idx_products_product_code; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_products_product_code ON public.products USING btree (product_code) WHERE (product_code IS NOT NULL);


--
-- Name: idx_products_slug; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_products_slug ON public.products USING btree (slug);


--
-- Name: idx_products_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_products_status ON public.products USING btree (status);


--
-- Name: idx_refund_obligations_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_refund_obligations_status ON public.refund_obligations USING btree (status, created_at);


--
-- Name: idx_service_reviews_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_service_reviews_created_at ON public.service_reviews USING btree (created_at);


--
-- Name: idx_service_reviews_customer_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_service_reviews_customer_id ON public.service_reviews USING btree (customer_id);


--
-- Name: idx_service_reviews_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_service_reviews_status ON public.service_reviews USING btree (status);


--
-- Name: idx_storefront_collection_products_order; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_storefront_collection_products_order ON public.storefront_collection_products USING btree (collection_id, sort_order, created_at);


--
-- Name: idx_users_role; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_users_role ON public.users USING btree (role);


--
-- Name: idx_users_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_users_status ON public.users USING btree (status);


--
-- Name: admin_permissions admin_permissions_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.admin_permissions
    ADD CONSTRAINT admin_permissions_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: categories categories_parent_category_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.categories
    ADD CONSTRAINT categories_parent_category_id_fkey FOREIGN KEY (parent_category_id) REFERENCES public.categories(id) ON DELETE RESTRICT;


--
-- Name: coupon_drop_scopes coupon_drop_scopes_coupon_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coupon_drop_scopes
    ADD CONSTRAINT coupon_drop_scopes_coupon_id_fkey FOREIGN KEY (coupon_id) REFERENCES public.coupons(id) ON DELETE CASCADE;


--
-- Name: coupon_drop_scopes coupon_drop_scopes_drop_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coupon_drop_scopes
    ADD CONSTRAINT coupon_drop_scopes_drop_id_fkey FOREIGN KEY (drop_id) REFERENCES public.drops(id) ON DELETE CASCADE;


--
-- Name: coupon_product_scopes coupon_product_scopes_coupon_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coupon_product_scopes
    ADD CONSTRAINT coupon_product_scopes_coupon_id_fkey FOREIGN KEY (coupon_id) REFERENCES public.coupons(id) ON DELETE CASCADE;


--
-- Name: coupon_product_scopes coupon_product_scopes_product_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coupon_product_scopes
    ADD CONSTRAINT coupon_product_scopes_product_id_fkey FOREIGN KEY (product_id) REFERENCES public.products(id) ON DELETE CASCADE;


--
-- Name: coupon_redemptions coupon_redemptions_coupon_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coupon_redemptions
    ADD CONSTRAINT coupon_redemptions_coupon_id_fkey FOREIGN KEY (coupon_id) REFERENCES public.coupons(id) ON DELETE RESTRICT;


--
-- Name: coupon_redemptions coupon_redemptions_customer_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coupon_redemptions
    ADD CONSTRAINT coupon_redemptions_customer_id_fkey FOREIGN KEY (customer_id) REFERENCES public.customers(id) ON DELETE RESTRICT;


--
-- Name: coupon_redemptions coupon_redemptions_order_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coupon_redemptions
    ADD CONSTRAINT coupon_redemptions_order_id_fkey FOREIGN KEY (order_id) REFERENCES public.orders(id) ON DELETE RESTRICT;


--
-- Name: courier_events courier_events_delivery_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.courier_events
    ADD CONSTRAINT courier_events_delivery_id_fkey FOREIGN KEY (delivery_id) REFERENCES public.deliveries(id) ON DELETE RESTRICT;


--
-- Name: courier_events courier_events_order_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.courier_events
    ADD CONSTRAINT courier_events_order_id_fkey FOREIGN KEY (order_id) REFERENCES public.orders(id) ON DELETE RESTRICT;


--
-- Name: customer_notices customer_notices_customer_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.customer_notices
    ADD CONSTRAINT customer_notices_customer_id_fkey FOREIGN KEY (customer_id) REFERENCES public.customers(id) ON DELETE SET NULL;


--
-- Name: customer_notices customer_notices_drop_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.customer_notices
    ADD CONSTRAINT customer_notices_drop_id_fkey FOREIGN KEY (drop_id) REFERENCES public.drops(id) ON DELETE SET NULL;


--
-- Name: customer_notices customer_notices_order_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.customer_notices
    ADD CONSTRAINT customer_notices_order_id_fkey FOREIGN KEY (order_id) REFERENCES public.orders(id) ON DELETE SET NULL;


--
-- Name: customer_notices customer_notices_outbox_event_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.customer_notices
    ADD CONSTRAINT customer_notices_outbox_event_id_fkey FOREIGN KEY (outbox_event_id) REFERENCES public.outbox_events(id) ON DELETE RESTRICT;


--
-- Name: deliveries deliveries_order_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.deliveries
    ADD CONSTRAINT deliveries_order_id_fkey FOREIGN KEY (order_id) REFERENCES public.orders(id) ON DELETE RESTRICT;


--
-- Name: delivery_attempts delivery_attempts_delivery_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.delivery_attempts
    ADD CONSTRAINT delivery_attempts_delivery_id_fkey FOREIGN KEY (delivery_id) REFERENCES public.deliveries(id) ON DELETE RESTRICT;


--
-- Name: delivery_attempts delivery_attempts_order_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.delivery_attempts
    ADD CONSTRAINT delivery_attempts_order_id_fkey FOREIGN KEY (order_id) REFERENCES public.orders(id) ON DELETE RESTRICT;


--
-- Name: drop_products drop_products_drop_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.drop_products
    ADD CONSTRAINT drop_products_drop_id_fkey FOREIGN KEY (drop_id) REFERENCES public.drops(id) ON DELETE CASCADE;


--
-- Name: drop_products drop_products_product_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.drop_products
    ADD CONSTRAINT drop_products_product_id_fkey FOREIGN KEY (product_id) REFERENCES public.products(id) ON DELETE RESTRICT;


--
-- Name: drop_term_products drop_term_products_product_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.drop_term_products
    ADD CONSTRAINT drop_term_products_product_id_fkey FOREIGN KEY (product_id) REFERENCES public.products(id) ON DELETE RESTRICT;


--
-- Name: drop_term_products drop_term_products_term_version_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.drop_term_products
    ADD CONSTRAINT drop_term_products_term_version_id_fkey FOREIGN KEY (term_version_id) REFERENCES public.drop_term_versions(id) ON DELETE RESTRICT;


--
-- Name: drop_term_variants drop_term_variants_term_product_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.drop_term_variants
    ADD CONSTRAINT drop_term_variants_term_product_id_fkey FOREIGN KEY (term_product_id) REFERENCES public.drop_term_products(id) ON DELETE RESTRICT;


--
-- Name: drop_term_variants drop_term_variants_variant_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.drop_term_variants
    ADD CONSTRAINT drop_term_variants_variant_id_fkey FOREIGN KEY (variant_id) REFERENCES public.product_variants(id) ON DELETE RESTRICT;


--
-- Name: drop_term_versions drop_term_versions_actor_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.drop_term_versions
    ADD CONSTRAINT drop_term_versions_actor_id_fkey FOREIGN KEY (actor_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: drop_term_versions drop_term_versions_drop_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.drop_term_versions
    ADD CONSTRAINT drop_term_versions_drop_id_fkey FOREIGN KEY (drop_id) REFERENCES public.drops(id) ON DELETE RESTRICT;


--
-- Name: drop_variants drop_variants_drop_product_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.drop_variants
    ADD CONSTRAINT drop_variants_drop_product_id_fkey FOREIGN KEY (drop_product_id) REFERENCES public.drop_products(id) ON DELETE CASCADE;


--
-- Name: drop_variants drop_variants_variant_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.drop_variants
    ADD CONSTRAINT drop_variants_variant_id_fkey FOREIGN KEY (variant_id) REFERENCES public.product_variants(id) ON DELETE RESTRICT;


--
-- Name: financial_document_events financial_document_events_document_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.financial_document_events
    ADD CONSTRAINT financial_document_events_document_id_fkey FOREIGN KEY (document_id) REFERENCES public.financial_documents(id) ON DELETE RESTRICT;


--
-- Name: financial_documents financial_documents_order_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.financial_documents
    ADD CONSTRAINT financial_documents_order_id_fkey FOREIGN KEY (order_id) REFERENCES public.orders(id) ON DELETE RESTRICT;


--
-- Name: financial_documents financial_documents_parent_document_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.financial_documents
    ADD CONSTRAINT financial_documents_parent_document_id_fkey FOREIGN KEY (parent_document_id) REFERENCES public.financial_documents(id) ON DELETE RESTRICT;


--
-- Name: financial_documents financial_documents_payment_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.financial_documents
    ADD CONSTRAINT financial_documents_payment_id_fkey FOREIGN KEY (payment_id) REFERENCES public.payments(id) ON DELETE RESTRICT;


--
-- Name: homepage_sections homepage_sections_collection_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.homepage_sections
    ADD CONSTRAINT homepage_sections_collection_id_fkey FOREIGN KEY (collection_id) REFERENCES public.storefront_collections(id) ON DELETE CASCADE;


--
-- Name: inventory_balances inventory_balances_location_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.inventory_balances
    ADD CONSTRAINT inventory_balances_location_id_fkey FOREIGN KEY (location_id) REFERENCES public.inventory_locations(id) ON DELETE RESTRICT;


--
-- Name: inventory_balances inventory_balances_variant_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.inventory_balances
    ADD CONSTRAINT inventory_balances_variant_id_fkey FOREIGN KEY (variant_id) REFERENCES public.product_variants(id) ON DELETE RESTRICT;


--
-- Name: inventory_movements inventory_movements_location_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.inventory_movements
    ADD CONSTRAINT inventory_movements_location_id_fkey FOREIGN KEY (location_id) REFERENCES public.inventory_locations(id) ON DELETE RESTRICT;


--
-- Name: inventory_movements inventory_movements_variant_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.inventory_movements
    ADD CONSTRAINT inventory_movements_variant_id_fkey FOREIGN KEY (variant_id) REFERENCES public.product_variants(id) ON DELETE RESTRICT;


--
-- Name: order_items order_items_drop_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.order_items
    ADD CONSTRAINT order_items_drop_id_fkey FOREIGN KEY (drop_id) REFERENCES public.drops(id) ON DELETE SET NULL;


--
-- Name: order_items order_items_drop_term_variant_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.order_items
    ADD CONSTRAINT order_items_drop_term_variant_id_fkey FOREIGN KEY (drop_term_variant_id) REFERENCES public.drop_term_variants(id) ON DELETE RESTRICT;


--
-- Name: order_items order_items_order_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.order_items
    ADD CONSTRAINT order_items_order_id_fkey FOREIGN KEY (order_id) REFERENCES public.orders(id) ON DELETE CASCADE;


--
-- Name: order_items order_items_product_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.order_items
    ADD CONSTRAINT order_items_product_id_fkey FOREIGN KEY (product_id) REFERENCES public.products(id) ON DELETE SET NULL;


--
-- Name: order_items order_items_variant_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.order_items
    ADD CONSTRAINT order_items_variant_id_fkey FOREIGN KEY (variant_id) REFERENCES public.product_variants(id) ON DELETE SET NULL;


--
-- Name: orders orders_coupon_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.orders
    ADD CONSTRAINT orders_coupon_id_fkey FOREIGN KEY (coupon_id) REFERENCES public.coupons(id) ON DELETE SET NULL;


--
-- Name: orders orders_customer_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.orders
    ADD CONSTRAINT orders_customer_id_fkey FOREIGN KEY (customer_id) REFERENCES public.customers(id) ON DELETE SET NULL;


--
-- Name: payment_attempt_commands payment_attempt_commands_payment_attempt_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.payment_attempt_commands
    ADD CONSTRAINT payment_attempt_commands_payment_attempt_id_fkey FOREIGN KEY (payment_attempt_id) REFERENCES public.payment_attempts(id) ON DELETE RESTRICT;


--
-- Name: payment_attempts payment_attempts_customer_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.payment_attempts
    ADD CONSTRAINT payment_attempts_customer_id_fkey FOREIGN KEY (customer_id) REFERENCES public.customers(id) ON DELETE RESTRICT;


--
-- Name: payment_attempts payment_attempts_order_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.payment_attempts
    ADD CONSTRAINT payment_attempts_order_id_fkey FOREIGN KEY (order_id) REFERENCES public.orders(id) ON DELETE RESTRICT;


--
-- Name: payment_attempts payment_attempts_replaces_attempt_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.payment_attempts
    ADD CONSTRAINT payment_attempts_replaces_attempt_id_fkey FOREIGN KEY (replaces_attempt_id) REFERENCES public.payment_attempts(id) ON DELETE RESTRICT;


--
-- Name: payment_attempts payment_attempts_verified_payment_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.payment_attempts
    ADD CONSTRAINT payment_attempts_verified_payment_id_fkey FOREIGN KEY (verified_payment_id) REFERENCES public.payments(id) ON DELETE RESTRICT;


--
-- Name: payments payments_order_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.payments
    ADD CONSTRAINT payments_order_id_fkey FOREIGN KEY (order_id) REFERENCES public.orders(id) ON DELETE RESTRICT;


--
-- Name: payments payments_parent_payment_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.payments
    ADD CONSTRAINT payments_parent_payment_id_fkey FOREIGN KEY (parent_payment_id) REFERENCES public.payments(id) ON DELETE RESTRICT;


--
-- Name: preorder_cancellation_requests preorder_cancellation_requests_order_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.preorder_cancellation_requests
    ADD CONSTRAINT preorder_cancellation_requests_order_id_fkey FOREIGN KEY (order_id) REFERENCES public.orders(id) ON DELETE RESTRICT;


--
-- Name: preorder_line_cancellations preorder_line_cancellations_order_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.preorder_line_cancellations
    ADD CONSTRAINT preorder_line_cancellations_order_item_id_fkey FOREIGN KEY (order_item_id) REFERENCES public.order_items(id) ON DELETE RESTRICT;


--
-- Name: product_content_sections product_content_sections_product_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_content_sections
    ADD CONSTRAINT product_content_sections_product_id_fkey FOREIGN KEY (product_id) REFERENCES public.products(id) ON DELETE CASCADE;


--
-- Name: product_images product_images_product_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_images
    ADD CONSTRAINT product_images_product_id_fkey FOREIGN KEY (product_id) REFERENCES public.products(id) ON DELETE CASCADE;


--
-- Name: product_option_values product_option_values_product_option_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_option_values
    ADD CONSTRAINT product_option_values_product_option_id_fkey FOREIGN KEY (product_option_id) REFERENCES public.product_options(id) ON DELETE RESTRICT;


--
-- Name: product_options product_options_product_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_options
    ADD CONSTRAINT product_options_product_id_fkey FOREIGN KEY (product_id) REFERENCES public.products(id) ON DELETE RESTRICT;


--
-- Name: product_reviews product_reviews_customer_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_reviews
    ADD CONSTRAINT product_reviews_customer_id_fkey FOREIGN KEY (customer_id) REFERENCES public.customers(id) ON DELETE CASCADE;


--
-- Name: product_reviews product_reviews_product_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_reviews
    ADD CONSTRAINT product_reviews_product_id_fkey FOREIGN KEY (product_id) REFERENCES public.products(id) ON DELETE CASCADE;


--
-- Name: product_sales product_sales_product_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_sales
    ADD CONSTRAINT product_sales_product_id_fkey FOREIGN KEY (product_id) REFERENCES public.products(id) ON DELETE CASCADE;


--
-- Name: product_sales product_sales_variant_belongs_to_product; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_sales
    ADD CONSTRAINT product_sales_variant_belongs_to_product FOREIGN KEY (product_id, variant_id) REFERENCES public.product_variants(product_id, id) ON DELETE CASCADE;


--
-- Name: product_variants product_variants_product_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.product_variants
    ADD CONSTRAINT product_variants_product_id_fkey FOREIGN KEY (product_id) REFERENCES public.products(id) ON DELETE RESTRICT;


--
-- Name: production_allocations production_allocations_order_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_allocations
    ADD CONSTRAINT production_allocations_order_item_id_fkey FOREIGN KEY (order_item_id) REFERENCES public.order_items(id) ON DELETE RESTRICT;


--
-- Name: production_allocations production_allocations_production_plan_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_allocations
    ADD CONSTRAINT production_allocations_production_plan_item_id_fkey FOREIGN KEY (production_plan_item_id) REFERENCES public.production_plan_items(id) ON DELETE RESTRICT;


--
-- Name: production_batch_commands production_batch_commands_production_batch_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_batch_commands
    ADD CONSTRAINT production_batch_commands_production_batch_id_fkey FOREIGN KEY (production_batch_id) REFERENCES public.production_batches(id) ON DELETE RESTRICT;


--
-- Name: production_batch_items production_batch_items_production_batch_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_batch_items
    ADD CONSTRAINT production_batch_items_production_batch_id_fkey FOREIGN KEY (production_batch_id) REFERENCES public.production_batches(id) ON DELETE RESTRICT;


--
-- Name: production_batch_items production_batch_items_production_plan_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_batch_items
    ADD CONSTRAINT production_batch_items_production_plan_item_id_fkey FOREIGN KEY (production_plan_item_id) REFERENCES public.production_plan_items(id) ON DELETE RESTRICT;


--
-- Name: production_batches production_batches_drop_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_batches
    ADD CONSTRAINT production_batches_drop_id_fkey FOREIGN KEY (drop_id) REFERENCES public.drops(id) ON DELETE RESTRICT;


--
-- Name: production_batches production_batches_production_plan_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_batches
    ADD CONSTRAINT production_batches_production_plan_id_fkey FOREIGN KEY (production_plan_id) REFERENCES public.production_plans(id) ON DELETE RESTRICT;


--
-- Name: production_batches production_batches_replaces_batch_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_batches
    ADD CONSTRAINT production_batches_replaces_batch_id_fkey FOREIGN KEY (replaces_batch_id) REFERENCES public.production_batches(id) ON DELETE RESTRICT;


--
-- Name: production_batches production_batches_vendor_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_batches
    ADD CONSTRAINT production_batches_vendor_id_fkey FOREIGN KEY (vendor_id) REFERENCES public.vendors(id) ON DELETE RESTRICT;


--
-- Name: production_plan_items production_plan_items_drop_term_variant_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_plan_items
    ADD CONSTRAINT production_plan_items_drop_term_variant_id_fkey FOREIGN KEY (drop_term_variant_id) REFERENCES public.drop_term_variants(id) ON DELETE RESTRICT;


--
-- Name: production_plan_items production_plan_items_production_plan_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_plan_items
    ADD CONSTRAINT production_plan_items_production_plan_id_fkey FOREIGN KEY (production_plan_id) REFERENCES public.production_plans(id) ON DELETE RESTRICT;


--
-- Name: production_plans production_plans_actor_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_plans
    ADD CONSTRAINT production_plans_actor_id_fkey FOREIGN KEY (actor_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: production_plans production_plans_drop_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_plans
    ADD CONSTRAINT production_plans_drop_id_fkey FOREIGN KEY (drop_id) REFERENCES public.drops(id) ON DELETE RESTRICT;


--
-- Name: production_plans production_plans_term_version_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_plans
    ADD CONSTRAINT production_plans_term_version_id_fkey FOREIGN KEY (term_version_id) REFERENCES public.drop_term_versions(id) ON DELETE RESTRICT;


--
-- Name: production_shortages production_shortages_production_batch_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_shortages
    ADD CONSTRAINT production_shortages_production_batch_item_id_fkey FOREIGN KEY (production_batch_item_id) REFERENCES public.production_batch_items(id) ON DELETE RESTRICT;


--
-- Name: production_shortages production_shortages_production_plan_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_shortages
    ADD CONSTRAINT production_shortages_production_plan_item_id_fkey FOREIGN KEY (production_plan_item_id) REFERENCES public.production_plan_items(id) ON DELETE RESTRICT;


--
-- Name: production_substitution_decisions production_substitution_decisions_substitution_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_substitution_decisions
    ADD CONSTRAINT production_substitution_decisions_substitution_id_fkey FOREIGN KEY (substitution_id) REFERENCES public.production_substitutions(id) ON DELETE RESTRICT;


--
-- Name: production_substitutions production_substitutions_decided_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_substitutions
    ADD CONSTRAINT production_substitutions_decided_by_fkey FOREIGN KEY (decided_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: production_substitutions production_substitutions_production_allocation_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_substitutions
    ADD CONSTRAINT production_substitutions_production_allocation_id_fkey FOREIGN KEY (production_allocation_id) REFERENCES public.production_allocations(id) ON DELETE RESTRICT;


--
-- Name: production_substitutions production_substitutions_replacement_variant_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_substitutions
    ADD CONSTRAINT production_substitutions_replacement_variant_id_fkey FOREIGN KEY (replacement_variant_id) REFERENCES public.product_variants(id) ON DELETE RESTRICT;


--
-- Name: products products_category_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.products
    ADD CONSTRAINT products_category_id_fkey FOREIGN KEY (category_id) REFERENCES public.categories(id);


--
-- Name: refund_obligations refund_obligations_order_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.refund_obligations
    ADD CONSTRAINT refund_obligations_order_id_fkey FOREIGN KEY (order_id) REFERENCES public.orders(id) ON DELETE RESTRICT;


--
-- Name: return_items return_items_order_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.return_items
    ADD CONSTRAINT return_items_order_item_id_fkey FOREIGN KEY (order_item_id) REFERENCES public.order_items(id) ON DELETE RESTRICT;


--
-- Name: return_items return_items_return_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.return_items
    ADD CONSTRAINT return_items_return_id_fkey FOREIGN KEY (return_id) REFERENCES public.returns(id) ON DELETE RESTRICT;


--
-- Name: returns returns_order_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.returns
    ADD CONSTRAINT returns_order_id_fkey FOREIGN KEY (order_id) REFERENCES public.orders(id) ON DELETE RESTRICT;


--
-- Name: returns returns_replacement_order_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.returns
    ADD CONSTRAINT returns_replacement_order_id_fkey FOREIGN KEY (replacement_order_id) REFERENCES public.orders(id) ON DELETE RESTRICT;


--
-- Name: service_reviews service_reviews_customer_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.service_reviews
    ADD CONSTRAINT service_reviews_customer_id_fkey FOREIGN KEY (customer_id) REFERENCES public.customers(id) ON DELETE CASCADE;


--
-- Name: stock_reservations stock_reservations_location_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.stock_reservations
    ADD CONSTRAINT stock_reservations_location_id_fkey FOREIGN KEY (location_id) REFERENCES public.inventory_locations(id) ON DELETE RESTRICT;


--
-- Name: stock_reservations stock_reservations_order_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.stock_reservations
    ADD CONSTRAINT stock_reservations_order_item_id_fkey FOREIGN KEY (order_item_id) REFERENCES public.order_items(id) ON DELETE RESTRICT;


--
-- Name: stock_reservations stock_reservations_variant_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.stock_reservations
    ADD CONSTRAINT stock_reservations_variant_id_fkey FOREIGN KEY (variant_id) REFERENCES public.product_variants(id) ON DELETE RESTRICT;


--
-- Name: storefront_collection_products storefront_collection_products_collection_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.storefront_collection_products
    ADD CONSTRAINT storefront_collection_products_collection_id_fkey FOREIGN KEY (collection_id) REFERENCES public.storefront_collections(id) ON DELETE CASCADE;


--
-- Name: storefront_collection_products storefront_collection_products_product_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.storefront_collection_products
    ADD CONSTRAINT storefront_collection_products_product_id_fkey FOREIGN KEY (product_id) REFERENCES public.products(id) ON DELETE RESTRICT;


--
-- Name: variant_option_values variant_option_values_option_value_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.variant_option_values
    ADD CONSTRAINT variant_option_values_option_value_id_fkey FOREIGN KEY (option_value_id) REFERENCES public.product_option_values(id) ON DELETE RESTRICT;


--
-- Name: variant_option_values variant_option_values_variant_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.variant_option_values
    ADD CONSTRAINT variant_option_values_variant_id_fkey FOREIGN KEY (variant_id) REFERENCES public.product_variants(id) ON DELETE RESTRICT;


--
-- PostgreSQL database dump complete
--


INSERT INTO public.inventory_locations(id, code, name) VALUES ('00000000-0000-0000-0000-000000000001', 'main', 'Main');
INSERT INTO public.homepage_sections (id, kind, title, description, action_label, sort_order)
VALUES
    (gen_random_uuid(), 'categories', 'Shop by category', '', 'All categories', 0),
    (gen_random_uuid(), 'new_arrivals', 'New arrivals', 'The latest ready-stock merchandise, available for dispatch after confirmation.', 'View new arrivals', 10),
    (gen_random_uuid(), 'on_sale', 'On sale', 'Current offers on ready-stock merchandise, with sale prices shown before you choose an option.', 'Shop all offers', 20),
    (gen_random_uuid(), 'trending_now', 'Trending now', 'Featured merchandise selected from the ideas and formats getting attention right now.', 'Explore featured products', 30),
    (gen_random_uuid(), 'active_drop', 'Current drop', 'A limited preorder campaign with a clear closing date and fulfilment promise.', 'View drop status', 40),
    (gen_random_uuid(), 'fresh_formats', 'Fresh formats, familiar ideas', 'New physical expressions of the concepts people asked us to bring back.', 'View all stock', 50);
-- +goose Down
DROP SCHEMA public CASCADE;
CREATE SCHEMA public;
