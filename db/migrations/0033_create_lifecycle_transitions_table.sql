-- +goose Up
CREATE TABLE lifecycle_transitions (
    id uuid PRIMARY KEY,
    aggregate_type text NOT NULL,
    aggregate_id uuid NOT NULL,
    from_state text,
    to_state text NOT NULL,
    reason text,
    actor_type text NOT NULL CHECK(actor_type IN ('customer','admin','system','courier')),
    actor_id uuid,
    idempotency_key text,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX idx_lifecycle_transitions_idempotency ON lifecycle_transitions(idempotency_key) WHERE idempotency_key IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS idx_lifecycle_transitions_idempotency;
DROP TABLE IF EXISTS lifecycle_transitions;
