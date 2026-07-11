-- +goose Up
CREATE TABLE idempotency_records (
    key text PRIMARY KEY,
    operation text NOT NULL,
    request_hash text NOT NULL,
    resource_type text,
    resource_id uuid,
    response_status int,
    response_body jsonb,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE IF EXISTS idempotency_records;
