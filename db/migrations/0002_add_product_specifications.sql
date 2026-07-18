-- +goose Up
CREATE TABLE product_specifications (
    id uuid PRIMARY KEY,
    product_id uuid NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    label text NOT NULL,
    value text NOT NULL,
    sort_order integer NOT NULL DEFAULT 0,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL DEFAULT now(),
    CONSTRAINT product_specifications_label_check CHECK (char_length(btrim(label)) BETWEEN 1 AND 80),
    CONSTRAINT product_specifications_value_check CHECK (char_length(btrim(value)) BETWEEN 1 AND 500),
    CONSTRAINT product_specifications_sort_order_check CHECK (sort_order >= 0)
);

CREATE UNIQUE INDEX product_specifications_product_label_key
    ON product_specifications (product_id, lower(btrim(label)));

CREATE INDEX idx_product_specifications_product_order
    ON product_specifications (product_id, sort_order, created_at);

ALTER TABLE products
    DROP CONSTRAINT products_gsm_check,
    DROP COLUMN fabric,
    DROP COLUMN gsm,
    DROP COLUMN fit,
    DROP COLUMN print_method,
    DROP COLUMN care_instructions,
    DROP COLUMN country_of_origin;

-- +goose Down
ALTER TABLE products
    ADD COLUMN fabric text,
    ADD COLUMN gsm integer,
    ADD COLUMN fit text,
    ADD COLUMN print_method text,
    ADD COLUMN care_instructions text,
    ADD COLUMN country_of_origin text,
    ADD CONSTRAINT products_gsm_check CHECK (gsm IS NULL OR gsm > 0);

DROP TABLE product_specifications;
