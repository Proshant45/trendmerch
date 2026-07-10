-- +goose Up
CREATE TABLE order_number_counters (
    order_date date PRIMARY KEY,
    last_value bigint NOT NULL CHECK (last_value > 0)
);

-- +goose Down
DROP TABLE IF EXISTS order_number_counters;
