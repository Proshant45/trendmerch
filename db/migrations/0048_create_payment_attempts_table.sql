-- +goose Up
CREATE TABLE payment_attempts (
    id                  uuid PRIMARY KEY,
    order_id            uuid NOT NULL REFERENCES orders(id) ON DELETE RESTRICT,
    customer_id         uuid NOT NULL REFERENCES customers(id) ON DELETE RESTRICT,
    method              text NOT NULL,
    amount              int NOT NULL CHECK(amount > 0),
    currency            text NOT NULL DEFAULT 'BDT' CHECK(currency = 'BDT'),
    sender_phone        text,
    external_reference  text,
    status              text NOT NULL CHECK(status IN ('submitted','verified','rejected','amount_mismatch','expired','cancelled')),
    rejection_reason    text,
    verified_payment_id uuid UNIQUE REFERENCES payments(id) ON DELETE RESTRICT,
    idempotency_key     text NOT NULL UNIQUE,
    request_hash        text NOT NULL,
    actor_type          text NOT NULL CHECK(actor_type IN ('customer','admin','system')),
    actor_id            uuid,
    created_at          timestamptz NOT NULL DEFAULT now(),
    updated_at          timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_payment_attempts_order ON payment_attempts(order_id, created_at DESC);
CREATE INDEX idx_payment_attempts_status ON payment_attempts(status, created_at DESC);
CREATE UNIQUE INDEX idx_payment_attempts_external_reference
    ON payment_attempts(method, external_reference)
    WHERE external_reference IS NOT NULL AND external_reference <> '';

-- +goose Down
DROP INDEX IF EXISTS idx_payment_attempts_external_reference;
DROP INDEX IF EXISTS idx_payment_attempts_status;
DROP INDEX IF EXISTS idx_payment_attempts_order;
DROP TABLE IF EXISTS payment_attempts;
