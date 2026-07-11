-- +goose Up
ALTER TABLE returns ADD COLUMN request_hash text NOT NULL DEFAULT '';
ALTER TABLE lifecycle_transitions ADD COLUMN request_hash text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE lifecycle_transitions DROP COLUMN request_hash;
ALTER TABLE returns DROP COLUMN request_hash;
