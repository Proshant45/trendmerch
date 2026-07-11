-- +goose Up
CREATE TABLE return_items (
    id uuid PRIMARY KEY,
    return_id uuid NOT NULL REFERENCES returns(id) ON DELETE RESTRICT,
    order_item_id uuid NOT NULL REFERENCES order_items(id) ON DELETE RESTRICT,
    quantity int NOT NULL CHECK(quantity > 0),
    disposition text CHECK(disposition IN ('sellable','damaged','rejected')),
    refund_amount int NOT NULL DEFAULT 0 CHECK(refund_amount >= 0),
    UNIQUE(return_id, order_item_id)
);

-- +goose Down
DROP TABLE IF EXISTS return_items;
