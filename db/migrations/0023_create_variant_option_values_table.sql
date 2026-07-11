-- +goose Up
CREATE TABLE variant_option_values (
    variant_id uuid NOT NULL REFERENCES product_variants(id) ON DELETE RESTRICT,
    option_value_id uuid NOT NULL REFERENCES product_option_values(id) ON DELETE RESTRICT,
    PRIMARY KEY(variant_id, option_value_id)
);

-- +goose Down
DROP TABLE IF EXISTS variant_option_values;
