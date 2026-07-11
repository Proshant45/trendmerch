-- +goose Up
ALTER TABLE products ADD COLUMN product_code text;
CREATE UNIQUE INDEX idx_products_product_code ON products(product_code) WHERE product_code IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS idx_products_product_code;
ALTER TABLE products DROP COLUMN IF EXISTS product_code;
