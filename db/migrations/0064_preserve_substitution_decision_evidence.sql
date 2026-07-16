-- +goose Up
ALTER TABLE production_substitution_decisions
    ADD COLUMN decision text NOT NULL CHECK (decision IN ('accepted','wait_replacement','cancelled')),
    ADD COLUMN contact_evidence text NOT NULL,
    ADD COLUMN reason text NOT NULL,
    ADD COLUMN actor_type text NOT NULL CHECK (actor_type IN ('customer','admin','system')),
    ADD COLUMN actor_id uuid;

-- +goose Down
ALTER TABLE production_substitution_decisions
    DROP COLUMN actor_id,
    DROP COLUMN actor_type,
    DROP COLUMN reason,
    DROP COLUMN contact_evidence,
    DROP COLUMN decision;
