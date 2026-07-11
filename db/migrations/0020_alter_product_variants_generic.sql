-- +goose Up
ALTER TABLE product_variants ADD COLUMN sku text;
ALTER TABLE product_variants ADD COLUMN combination_key text;
ALTER TABLE product_variants DROP CONSTRAINT IF EXISTS product_variants_product_id_size_color_name_tshirt_type_key;
CREATE UNIQUE INDEX idx_product_variants_sku ON product_variants(sku) WHERE sku IS NOT NULL;
CREATE UNIQUE INDEX idx_product_variants_combination ON product_variants(product_id, combination_key) WHERE combination_key IS NOT NULL;
ALTER TABLE product_variants DROP CONSTRAINT IF EXISTS product_variants_reserved_quantity_check;
ALTER TABLE product_variants DROP CONSTRAINT IF EXISTS product_variants_check;

-- +goose Down
DROP INDEX IF EXISTS idx_product_variants_combination;
DROP INDEX IF EXISTS idx_product_variants_sku;
ALTER TABLE product_variants DROP COLUMN IF EXISTS combination_key;
ALTER TABLE product_variants DROP COLUMN IF EXISTS sku;
ALTER TABLE product_variants
    ADD CONSTRAINT product_variants_product_id_size_color_name_tshirt_type_key
    UNIQUE (product_id, size, color_name, tshirt_type);
ALTER TABLE product_variants
    ADD CONSTRAINT product_variants_reserved_quantity_check CHECK (reserved_quantity >= 0);
ALTER TABLE product_variants
    ADD CONSTRAINT product_variants_check CHECK (reserved_quantity <= stock_quantity);
