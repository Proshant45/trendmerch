-- +goose Up
CREATE TABLE product_images (
    id          uuid PRIMARY KEY,
    product_id  uuid NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    object_key  text NOT NULL UNIQUE,
    url         text NOT NULL,
    alt_text    text,
    image_type  text NOT NULL,
    sort_order  int NOT NULL DEFAULT 0,
    is_primary  boolean NOT NULL DEFAULT false,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_product_images_product_id ON product_images (product_id);
CREATE INDEX idx_product_images_product_sort ON product_images (product_id, sort_order);
CREATE UNIQUE INDEX idx_product_images_one_primary ON product_images (product_id) WHERE is_primary = true;

-- +goose Down
DROP INDEX IF EXISTS idx_product_images_one_primary;
DROP INDEX IF EXISTS idx_product_images_product_sort;
DROP INDEX IF EXISTS idx_product_images_product_id;
DROP TABLE IF EXISTS product_images;
