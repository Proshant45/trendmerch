-- +goose Up
CREATE TABLE returns (
    id uuid PRIMARY KEY,
    order_id uuid NOT NULL REFERENCES orders(id) ON DELETE RESTRICT,
    status text NOT NULL CHECK(status IN ('requested','received','inspected','rejected')),
    actor_type text NOT NULL CHECK(actor_type IN ('customer','admin','system','courier')),
    actor_id uuid,
    reason text,
    idempotency_key text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE IF EXISTS returns;
