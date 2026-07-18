-- +goose Up
CREATE UNIQUE INDEX idx_product_variants_sku ON product_variants(sku) WHERE sku IS NOT NULL;
CREATE UNIQUE INDEX idx_product_variants_combination ON product_variants(product_id, combination_key) WHERE combination_key IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS idx_product_variants_combination;
DROP INDEX IF EXISTS idx_product_variants_sku;
