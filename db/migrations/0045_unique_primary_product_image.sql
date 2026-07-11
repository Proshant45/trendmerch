-- +goose Up
WITH ranked AS (
    SELECT id, row_number() OVER (PARTITION BY product_id ORDER BY created_at, id) AS position
    FROM product_images WHERE is_primary = true
)
UPDATE product_images SET is_primary = false
WHERE id IN (SELECT id FROM ranked WHERE position > 1);

CREATE UNIQUE INDEX IF NOT EXISTS idx_product_images_one_primary
    ON product_images(product_id) WHERE is_primary = true;

-- +goose Down
DROP INDEX IF EXISTS idx_product_images_one_primary;
