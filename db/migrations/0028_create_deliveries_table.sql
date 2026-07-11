-- +goose Up
CREATE TABLE deliveries (
    id uuid PRIMARY KEY,
    order_id uuid NOT NULL UNIQUE REFERENCES orders(id) ON DELETE RESTRICT,
    status text NOT NULL CHECK(status IN ('ready','dispatched','delivered','returned')),
    courier_provider text,
    courier_reference text,
    dispatched_at timestamptz,
    delivered_at timestamptz,
    returned_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE IF EXISTS deliveries;
