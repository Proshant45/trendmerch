-- +goose Up
CREATE TABLE payment_attempt_commands (
    id uuid PRIMARY KEY,
    payment_attempt_id uuid NOT NULL REFERENCES payment_attempts(id) ON DELETE RESTRICT,
    idempotency_key text NOT NULL UNIQUE,
    operation text NOT NULL CHECK (operation IN ('verify', 'reject')),
    request_hash text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_payment_attempt_commands_attempt ON payment_attempt_commands(payment_attempt_id, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS payment_attempt_commands;
