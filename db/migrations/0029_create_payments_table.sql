-- +goose Up
CREATE TABLE payments (
    id uuid PRIMARY KEY,
    order_id uuid NOT NULL REFERENCES orders(id) ON DELETE RESTRICT,
    parent_payment_id uuid REFERENCES payments(id) ON DELETE RESTRICT,
    kind text NOT NULL CHECK(kind IN ('payment','refund')),
    amount int NOT NULL CHECK(amount > 0),
    currency text NOT NULL DEFAULT 'BDT' CHECK(currency = 'BDT'),
    method text NOT NULL,
    status text NOT NULL CHECK(status IN ('submitted','verified','rejected','completed','failed')),
    external_reference text,
    reason text,
    actor_type text NOT NULL CHECK(actor_type IN ('customer','admin','system','courier')),
    actor_id uuid,
    idempotency_key text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE IF EXISTS payments;
