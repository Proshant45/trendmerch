-- +goose Up
CREATE TABLE product_variants (
    id                uuid PRIMARY KEY,
    product_id        uuid NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    size              text NOT NULL,
    color_name        text NOT NULL,
    color_hex         text,
    tshirt_type       text NOT NULL DEFAULT 'regular',
    price_override    int CHECK (price_override IS NULL OR price_override >= 0),
    stock_quantity    int NOT NULL DEFAULT 0 CHECK (stock_quantity >= 0),
    reserved_quantity int NOT NULL DEFAULT 0 CHECK (reserved_quantity >= 0),
    active            boolean NOT NULL DEFAULT true,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now(),
    UNIQUE (product_id, size, color_name, tshirt_type),
    CHECK (reserved_quantity <= stock_quantity)
);

CREATE INDEX idx_product_variants_product_id ON product_variants (product_id);
CREATE INDEX idx_product_variants_active ON product_variants (active);

-- +goose Down
DROP INDEX IF EXISTS idx_product_variants_active;
DROP INDEX IF EXISTS idx_product_variants_product_id;
DROP TABLE IF EXISTS product_variants;
