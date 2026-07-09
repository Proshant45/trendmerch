-- +goose Up
CREATE TABLE orders (
    id                          uuid PRIMARY KEY,
    order_number                text NOT NULL UNIQUE,
    customer_id                 uuid REFERENCES customers(id) ON DELETE SET NULL,
    customer_name               text NOT NULL,
    customer_phone_raw          text NOT NULL,
    customer_phone_normalized   text NOT NULL,
    customer_email              text,
    delivery_address            text NOT NULL,
    district                    text,
    area                        text,
    source_platform             text,
    source_ref                  text,
    utm_source                  text,
    utm_medium                  text,
    utm_campaign                text,
    order_type                  text NOT NULL,
    subtotal                    int NOT NULL CHECK (subtotal >= 0),
    delivery_charge             int NOT NULL DEFAULT 0 CHECK (delivery_charge >= 0),
    discount                    int NOT NULL DEFAULT 0 CHECK (discount >= 0),
    total                       int NOT NULL CHECK (total >= 0),
    advance_required            int NOT NULL DEFAULT 0 CHECK (advance_required >= 0),
    amount_due                  int NOT NULL DEFAULT 0 CHECK (amount_due >= 0),
    payment_plan                text NOT NULL,
    primary_payment_method      text,
    remaining_payment_method    text,
    payment_status              text NOT NULL DEFAULT 'unpaid',
    order_status                text NOT NULL DEFAULT 'pending_confirmation',
    delivery_status             text NOT NULL DEFAULT 'not_ready',
    notes_customer              text,
    notes_admin                 text,
    confirmed_at                timestamptz,
    cancelled_at                timestamptz,
    completed_at                timestamptz,
    created_at                  timestamptz NOT NULL DEFAULT now(),
    updated_at                  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_orders_order_number ON orders (order_number);
CREATE INDEX idx_orders_customer_id ON orders (customer_id);
CREATE INDEX idx_orders_customer_phone_normalized ON orders (customer_phone_normalized);
CREATE INDEX idx_orders_order_status ON orders (order_status);
CREATE INDEX idx_orders_payment_status ON orders (payment_status);
CREATE INDEX idx_orders_delivery_status ON orders (delivery_status);
CREATE INDEX idx_orders_created_at ON orders (created_at);

-- +goose Down
DROP INDEX IF EXISTS idx_orders_created_at;
DROP INDEX IF EXISTS idx_orders_delivery_status;
DROP INDEX IF EXISTS idx_orders_payment_status;
DROP INDEX IF EXISTS idx_orders_order_status;
DROP INDEX IF EXISTS idx_orders_customer_phone_normalized;
DROP INDEX IF EXISTS idx_orders_customer_id;
DROP INDEX IF EXISTS idx_orders_order_number;
DROP TABLE IF EXISTS orders;
