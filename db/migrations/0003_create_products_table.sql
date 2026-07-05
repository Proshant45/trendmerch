-- +goose Up
CREATE TABLE products (
    id          uuid PRIMARY KEY,
    category_id uuid NOT NULL REFERENCES categories(id),
    name        text NOT NULL,
    slug        text NOT NULL UNIQUE,
    description text,
    base_price  int NOT NULL CHECK (base_price >= 0),
    status      text NOT NULL DEFAULT 'draft',
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_products_category_id ON products (category_id);
CREATE INDEX idx_products_status ON products (status);
CREATE INDEX idx_products_slug ON products (slug);

-- +goose Down
DROP INDEX IF EXISTS idx_products_slug;
DROP INDEX IF EXISTS idx_products_status;
DROP INDEX IF EXISTS idx_products_category_id;
DROP TABLE IF EXISTS products;
