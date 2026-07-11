-- +goose Up
ALTER TABLE payments ADD COLUMN request_hash text NOT NULL DEFAULT '';

-- Existing development rows predate request fingerprints. Their keys remain
-- reserved; replaying them will correctly conflict instead of guessing intent.

-- +goose Down
ALTER TABLE payments DROP COLUMN request_hash;
