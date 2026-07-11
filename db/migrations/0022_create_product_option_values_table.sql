-- +goose Up
CREATE TABLE product_option_values (
    id uuid PRIMARY KEY,
    product_option_id uuid NOT NULL REFERENCES product_options(id) ON DELETE RESTRICT,
    label text NOT NULL,
    swatch_hex text,
    image_url text,
    sort_order int NOT NULL DEFAULT 0,
    active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE(product_option_id, label)
);

-- +goose Down
DROP TABLE IF EXISTS product_option_values;
