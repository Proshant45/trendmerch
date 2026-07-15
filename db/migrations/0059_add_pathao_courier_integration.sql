-- +goose Up
ALTER TABLE product_variants ADD COLUMN shipping_weight_grams integer CHECK (shipping_weight_grams > 0);
ALTER TABLE order_items ADD COLUMN unit_shipping_weight_grams integer CHECK (unit_shipping_weight_grams > 0);
ALTER TABLE deliveries RENAME COLUMN courier_provider TO provider;
ALTER TABLE deliveries RENAME COLUMN courier_reference TO consignment_id;
ALTER TABLE deliveries ADD COLUMN booking_state text NOT NULL DEFAULT 'unbooked' CHECK (booking_state IN ('unbooked','requesting','booked','unknown','failed'));
ALTER TABLE deliveries ADD COLUMN booking_idempotency_key text;
ALTER TABLE deliveries ADD COLUMN latest_provider_status text;
ALTER TABLE deliveries ADD COLUMN provider_store_id bigint;
ALTER TABLE deliveries ADD COLUMN provider_city_id bigint;
ALTER TABLE deliveries ADD COLUMN provider_zone_id bigint;
ALTER TABLE deliveries ADD COLUMN provider_area_id bigint;
ALTER TABLE deliveries ADD COLUMN delivery_type integer CHECK (delivery_type IN (48,12));
ALTER TABLE deliveries ADD COLUMN shipment_weight_grams integer CHECK (shipment_weight_grams > 0);
ALTER TABLE deliveries ADD COLUMN cod_amount integer CHECK (cod_amount >= 0);
ALTER TABLE deliveries ADD COLUMN quoted_courier_fee integer CHECK (quoted_courier_fee >= 0);
ALTER TABLE deliveries ADD COLUMN actual_courier_fee integer CHECK (actual_courier_fee >= 0);
ALTER TABLE deliveries ADD COLUMN special_instructions text;
ALTER TABLE deliveries ADD COLUMN booked_at timestamptz;
ALTER TABLE deliveries ADD COLUMN provider_updated_at timestamptz;
ALTER TABLE deliveries ADD COLUMN reconciliation_required boolean NOT NULL DEFAULT false;
ALTER TABLE deliveries ADD COLUMN reconciliation_reason text;
CREATE UNIQUE INDEX deliveries_provider_consignment_unique ON deliveries(provider, consignment_id) WHERE provider IS NOT NULL AND consignment_id IS NOT NULL;
CREATE UNIQUE INDEX deliveries_booking_key_unique ON deliveries(booking_idempotency_key) WHERE booking_idempotency_key IS NOT NULL;

CREATE TABLE courier_tokens (
    provider text PRIMARY KEY,
    encrypted_access_token bytea NOT NULL,
    encrypted_refresh_token bytea,
    expires_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE courier_events (
    id uuid PRIMARY KEY,
    provider text NOT NULL,
    delivery_id uuid REFERENCES deliveries(id) ON DELETE RESTRICT,
    order_id uuid REFERENCES orders(id) ON DELETE RESTRICT,
    consignment_id text,
    merchant_order_id text,
    event_name text NOT NULL,
    provider_status text,
    provider_timestamp timestamptz,
    payload jsonb NOT NULL,
    collected_amount integer CHECK (collected_amount >= 0),
    invoice_id text,
    return_reference text,
    deduplication_hash text NOT NULL UNIQUE,
    processing_state text NOT NULL DEFAULT 'pending' CHECK (processing_state IN ('pending','applied','needs_review','unmatched')),
    processing_error text,
    created_at timestamptz NOT NULL DEFAULT now(),
    processed_at timestamptz
);
CREATE INDEX courier_events_delivery_timeline ON courier_events(delivery_id, COALESCE(provider_timestamp, created_at), created_at);
CREATE INDEX courier_events_pending ON courier_events(processing_state) WHERE processing_state = 'pending';

-- +goose Down
DROP TABLE IF EXISTS courier_events;
DROP TABLE IF EXISTS courier_tokens;
DROP INDEX IF EXISTS deliveries_booking_key_unique;
DROP INDEX IF EXISTS deliveries_provider_consignment_unique;
ALTER TABLE deliveries DROP COLUMN IF EXISTS reconciliation_reason, DROP COLUMN IF EXISTS reconciliation_required, DROP COLUMN IF EXISTS provider_updated_at, DROP COLUMN IF EXISTS booked_at, DROP COLUMN IF EXISTS special_instructions, DROP COLUMN IF EXISTS actual_courier_fee, DROP COLUMN IF EXISTS quoted_courier_fee, DROP COLUMN IF EXISTS cod_amount, DROP COLUMN IF EXISTS shipment_weight_grams, DROP COLUMN IF EXISTS delivery_type, DROP COLUMN IF EXISTS provider_area_id, DROP COLUMN IF EXISTS provider_zone_id, DROP COLUMN IF EXISTS provider_city_id, DROP COLUMN IF EXISTS provider_store_id, DROP COLUMN IF EXISTS latest_provider_status, DROP COLUMN IF EXISTS booking_idempotency_key, DROP COLUMN IF EXISTS booking_state;
ALTER TABLE deliveries RENAME COLUMN consignment_id TO courier_reference;
ALTER TABLE deliveries RENAME COLUMN provider TO courier_provider;
ALTER TABLE order_items DROP COLUMN IF EXISTS unit_shipping_weight_grams;
ALTER TABLE product_variants DROP COLUMN IF EXISTS shipping_weight_grams;
