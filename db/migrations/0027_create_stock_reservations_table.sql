-- +goose Up
CREATE TABLE stock_reservations (
    id uuid PRIMARY KEY,
    order_item_id uuid NOT NULL REFERENCES order_items(id) ON DELETE RESTRICT,
    variant_id uuid NOT NULL REFERENCES product_variants(id) ON DELETE RESTRICT,
    location_id uuid NOT NULL REFERENCES inventory_locations(id) ON DELETE RESTRICT,
    quantity int NOT NULL CHECK(quantity > 0),
    state text NOT NULL CHECK(state IN ('active','released','consumed')),
    idempotency_key text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now(),
    released_at timestamptz,
    consumed_at timestamptz,
    UNIQUE(order_item_id)
);

-- +goose Down
DROP TABLE IF EXISTS stock_reservations;
