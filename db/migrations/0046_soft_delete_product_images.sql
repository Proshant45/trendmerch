-- +goose Up
ALTER TABLE product_images ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ;

ALTER TABLE product_images DROP CONSTRAINT IF EXISTS product_images_object_key_key;
DROP INDEX IF EXISTS idx_product_images_one_primary;

CREATE UNIQUE INDEX IF NOT EXISTS idx_product_images_active_object_key
    ON product_images(object_key) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_product_images_one_primary
    ON product_images(product_id) WHERE is_primary = true AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_product_images_deleted_at ON product_images(deleted_at);

-- +goose Down
DROP INDEX IF EXISTS idx_product_images_deleted_at;
DROP INDEX IF EXISTS idx_product_images_one_primary;
DROP INDEX IF EXISTS idx_product_images_active_object_key;
ALTER TABLE product_images ADD CONSTRAINT product_images_object_key_key UNIQUE (object_key);
ALTER TABLE product_images DROP COLUMN IF EXISTS deleted_at;
CREATE UNIQUE INDEX idx_product_images_one_primary
    ON product_images(product_id) WHERE is_primary = true;
