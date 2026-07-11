-- +goose Up
ALTER TABLE returns ADD COLUMN replacement_order_id uuid UNIQUE REFERENCES orders(id) ON DELETE RESTRICT;

-- +goose Down
ALTER TABLE returns DROP COLUMN replacement_order_id;
