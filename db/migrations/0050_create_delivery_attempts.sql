-- +goose Up
ALTER TABLE deliveries DROP CONSTRAINT IF EXISTS deliveries_status_check;
ALTER TABLE deliveries ADD CONSTRAINT deliveries_status_check
    CHECK (status IN ('ready', 'dispatched', 'failed', 'delivered', 'returned'));

CREATE TABLE delivery_attempts (
    id uuid PRIMARY KEY,
    delivery_id uuid NOT NULL REFERENCES deliveries(id) ON DELETE RESTRICT,
    order_id uuid NOT NULL REFERENCES orders(id) ON DELETE RESTRICT,
    attempt_number integer NOT NULL CHECK (attempt_number > 0),
    status text NOT NULL CHECK (status IN ('in_transit', 'failed', 'succeeded')),
    failure_reason text,
    idempotency_key text NOT NULL UNIQUE,
    actor_type text NOT NULL,
    actor_id uuid,
    attempted_at timestamptz NOT NULL DEFAULT now(),
    failed_at timestamptz,
    succeeded_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (delivery_id, attempt_number)
);

CREATE INDEX idx_delivery_attempts_order ON delivery_attempts(order_id, created_at DESC);
CREATE INDEX idx_delivery_attempts_pending ON delivery_attempts(status) WHERE status = 'in_transit';

-- +goose Down
DROP TABLE IF EXISTS delivery_attempts;
ALTER TABLE deliveries DROP CONSTRAINT IF EXISTS deliveries_status_check;
ALTER TABLE deliveries ADD CONSTRAINT deliveries_status_check
    CHECK (status IN ('ready', 'dispatched', 'delivered', 'returned'));
