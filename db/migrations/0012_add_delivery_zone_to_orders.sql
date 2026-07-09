-- +goose Up
ALTER TABLE orders
    ADD COLUMN delivery_zone text NOT NULL DEFAULT 'inside_dhaka';

CREATE INDEX idx_orders_delivery_zone ON orders (delivery_zone);

-- +goose Down
DROP INDEX IF EXISTS idx_orders_delivery_zone;

ALTER TABLE orders
    DROP COLUMN IF EXISTS delivery_zone;
