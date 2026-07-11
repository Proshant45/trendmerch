-- +goose Up
ALTER TABLE product_variants ALTER COLUMN tshirt_type SET DEFAULT '';
UPDATE product_variants SET tshirt_type = '' WHERE combination_key IS NOT NULL;

-- +goose Down
UPDATE product_variants SET tshirt_type = 'regular' WHERE tshirt_type = '';
ALTER TABLE product_variants ALTER COLUMN tshirt_type SET DEFAULT 'regular';
