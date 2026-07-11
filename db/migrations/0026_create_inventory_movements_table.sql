-- +goose Up
CREATE TABLE inventory_movements (
    id uuid PRIMARY KEY,
    variant_id uuid NOT NULL REFERENCES product_variants(id) ON DELETE RESTRICT,
    location_id uuid NOT NULL REFERENCES inventory_locations(id) ON DELETE RESTRICT,
    quantity_delta int NOT NULL CHECK(quantity_delta <> 0),
    reason text NOT NULL CHECK(reason IN ('initial_stock','restock','correction_increase','correction_decrease','dispatch','return_to_stock','damage','loss')),
    note text,
    source_type text,
    source_id uuid,
    actor_type text NOT NULL CHECK(actor_type IN ('customer','admin','system','courier')),
    actor_id uuid,
    idempotency_key text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE IF EXISTS inventory_movements;
