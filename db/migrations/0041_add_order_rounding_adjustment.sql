-- +goose Up
ALTER TABLE orders ADD COLUMN rounding_adjustment int NOT NULL DEFAULT 0;

-- Existing development orders retain their recorded totals. New and updated
-- orders explicitly record nearest-taka half-up settlement adjustments.

-- +goose Down
ALTER TABLE orders DROP COLUMN rounding_adjustment;
