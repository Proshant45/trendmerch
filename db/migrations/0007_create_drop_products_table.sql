-- +goose Up
CREATE TABLE drop_products (
    id              uuid PRIMARY KEY,
    drop_id         uuid NOT NULL REFERENCES drops(id) ON DELETE CASCADE,
    product_id      uuid NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    sort_order      int NOT NULL DEFAULT 0,
    featured        boolean NOT NULL DEFAULT false,
    drop_price_bdt  int CHECK (drop_price_bdt IS NULL OR drop_price_bdt >= 0),
    created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX idx_drop_products_drop_product ON drop_products (drop_id, product_id);
CREATE INDEX idx_drop_products_product_id ON drop_products (product_id);

-- +goose Down
DROP INDEX IF EXISTS idx_drop_products_product_id;
DROP INDEX IF EXISTS idx_drop_products_drop_product;
DROP TABLE IF EXISTS drop_products;
