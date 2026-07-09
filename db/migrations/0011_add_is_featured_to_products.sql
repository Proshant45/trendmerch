-- +goose Up
ALTER TABLE products
    ADD COLUMN is_featured boolean NOT NULL DEFAULT false;

CREATE INDEX idx_products_active_featured_created_at
    ON products (is_featured, created_at DESC)
    WHERE status = 'active';

-- +goose Down
DROP INDEX IF EXISTS idx_products_active_featured_created_at;

ALTER TABLE products
    DROP COLUMN IF EXISTS is_featured;
