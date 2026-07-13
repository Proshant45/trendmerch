-- +goose Up
ALTER TABLE drop_products
    ADD COLUMN production_minimum int CHECK (production_minimum IS NULL OR production_minimum > 0);

CREATE TABLE drop_variants (
    id               uuid PRIMARY KEY,
    drop_product_id  uuid NOT NULL REFERENCES drop_products(id) ON DELETE CASCADE,
    variant_id       uuid NOT NULL REFERENCES product_variants(id) ON DELETE RESTRICT,
    preorder_price   int NOT NULL CHECK (preorder_price >= 0),
    required_advance int NOT NULL CHECK (required_advance >= 0 AND required_advance <= preorder_price),
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    UNIQUE (drop_product_id, variant_id)
);

CREATE INDEX idx_drop_variants_variant_id ON drop_variants (variant_id);

-- +goose Down
DROP INDEX IF EXISTS idx_drop_variants_variant_id;
DROP TABLE IF EXISTS drop_variants;
ALTER TABLE drop_products DROP COLUMN IF EXISTS production_minimum;
