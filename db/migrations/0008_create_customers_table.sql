-- +goose Up
CREATE TABLE customers (
    id                      uuid PRIMARY KEY,
    name                    text,
    phone_raw               text NOT NULL,
    phone_normalized        text NOT NULL UNIQUE,
    email                   text,
    default_district        text,
    default_area            text,
    default_address         text,
    failed_delivery_count   int NOT NULL DEFAULT 0 CHECK (failed_delivery_count >= 0),
    successful_order_count int NOT NULL DEFAULT 0 CHECK (successful_order_count >= 0),
    notes                   text,
    created_at              timestamptz NOT NULL DEFAULT now(),
    updated_at              timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_customers_phone_normalized ON customers (phone_normalized);

-- +goose Down
DROP INDEX IF EXISTS idx_customers_phone_normalized;
DROP TABLE IF EXISTS customers;
