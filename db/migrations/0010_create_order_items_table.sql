-- +goose Up
CREATE TABLE order_items (
    id                      uuid PRIMARY KEY,
    order_id                uuid NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id              uuid REFERENCES products(id) ON DELETE SET NULL,
    variant_id              uuid REFERENCES product_variants(id) ON DELETE SET NULL,
    drop_id                 uuid REFERENCES drops(id) ON DELETE SET NULL,
    product_name_snapshot   text NOT NULL,
    variant_label_snapshot  text,
    tshirt_type_snapshot    text,
    size_snapshot           text,
    color_snapshot          text,
    unit_price              int NOT NULL CHECK (unit_price >= 0),
    quantity                int NOT NULL CHECK (quantity > 0),
    line_total              int NOT NULL CHECK (line_total >= 0),
    fulfillment_type        text NOT NULL,
    created_at              timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_order_items_order_id ON order_items (order_id);
CREATE INDEX idx_order_items_product_id ON order_items (product_id);
CREATE INDEX idx_order_items_variant_id ON order_items (variant_id);
CREATE INDEX idx_order_items_drop_id ON order_items (drop_id);
CREATE INDEX idx_order_items_fulfillment_type ON order_items (fulfillment_type);

-- +goose Down
DROP INDEX IF EXISTS idx_order_items_fulfillment_type;
DROP INDEX IF EXISTS idx_order_items_drop_id;
DROP INDEX IF EXISTS idx_order_items_variant_id;
DROP INDEX IF EXISTS idx_order_items_product_id;
DROP INDEX IF EXISTS idx_order_items_order_id;
DROP TABLE IF EXISTS order_items;
