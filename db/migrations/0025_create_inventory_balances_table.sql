-- +goose Up
CREATE TABLE inventory_balances (
    variant_id uuid NOT NULL REFERENCES product_variants(id) ON DELETE RESTRICT,
    location_id uuid NOT NULL REFERENCES inventory_locations(id) ON DELETE RESTRICT,
    on_hand_quantity int NOT NULL DEFAULT 0 CHECK(on_hand_quantity >= 0),
    reserved_quantity int NOT NULL DEFAULT 0 CHECK(reserved_quantity >= 0),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY(variant_id, location_id)
);

-- +goose Down
DROP TABLE IF EXISTS inventory_balances;
