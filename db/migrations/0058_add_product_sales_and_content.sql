-- +goose Up
ALTER TABLE products
    ADD COLUMN short_description text,
    ADD COLUMN long_description text,
    ADD COLUMN fabric text,
    ADD COLUMN gsm int CHECK (gsm IS NULL OR gsm > 0),
    ADD COLUMN fit text,
    ADD COLUMN print_method text,
    ADD COLUMN care_instructions text,
    ADD COLUMN country_of_origin text;

UPDATE products
SET short_description = description
WHERE description IS NOT NULL AND description <> '';

CREATE TABLE product_content_sections (
    id          uuid PRIMARY KEY,
    product_id  uuid NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    section_type text NOT NULL,
    title       text NOT NULL,
    body        text NOT NULL,
    sort_order  int NOT NULL DEFAULT 0 CHECK (sort_order >= 0),
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_product_content_sections_product_sort
    ON product_content_sections(product_id, sort_order, created_at);

CREATE TABLE product_sales (
    id          uuid PRIMARY KEY,
    product_id  uuid NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    variant_id  uuid,
    sale_price  int NOT NULL CHECK (sale_price >= 0),
    label       text NOT NULL DEFAULT '',
    starts_at   timestamptz NOT NULL,
    ends_at     timestamptz NOT NULL,
    active      boolean NOT NULL DEFAULT true,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    CHECK (ends_at > starts_at)
);

CREATE UNIQUE INDEX idx_product_variants_product_id_id ON product_variants(product_id, id);
ALTER TABLE product_sales ADD CONSTRAINT product_sales_variant_belongs_to_product
    FOREIGN KEY (product_id, variant_id) REFERENCES product_variants(product_id, id) ON DELETE CASCADE;

CREATE EXTENSION IF NOT EXISTS btree_gist;
ALTER TABLE product_sales ADD CONSTRAINT product_sales_no_overlapping_product_windows
    EXCLUDE USING gist (product_id WITH =, tstzrange(starts_at, ends_at, '[)') WITH &&)
    WHERE (active AND variant_id IS NULL);
ALTER TABLE product_sales ADD CONSTRAINT product_sales_no_overlapping_variant_windows
    EXCLUDE USING gist (variant_id WITH =, tstzrange(starts_at, ends_at, '[)') WITH &&)
    WHERE (active AND variant_id IS NOT NULL);

CREATE INDEX idx_product_sales_product_window
    ON product_sales(product_id, active, starts_at, ends_at);
CREATE INDEX idx_product_sales_variant_window
    ON product_sales(variant_id, active, starts_at, ends_at)
    WHERE variant_id IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS idx_product_sales_variant_window;
DROP INDEX IF EXISTS idx_product_sales_product_window;
ALTER TABLE IF EXISTS product_sales DROP CONSTRAINT IF EXISTS product_sales_no_overlapping_variant_windows;
ALTER TABLE IF EXISTS product_sales DROP CONSTRAINT IF EXISTS product_sales_no_overlapping_product_windows;
ALTER TABLE IF EXISTS product_sales DROP CONSTRAINT IF EXISTS product_sales_variant_belongs_to_product;
DROP TABLE IF EXISTS product_sales;
DROP INDEX IF EXISTS idx_product_variants_product_id_id;
DROP INDEX IF EXISTS idx_product_content_sections_product_sort;
DROP TABLE IF EXISTS product_content_sections;
ALTER TABLE products
    DROP COLUMN IF EXISTS country_of_origin,
    DROP COLUMN IF EXISTS care_instructions,
    DROP COLUMN IF EXISTS print_method,
    DROP COLUMN IF EXISTS fit,
    DROP COLUMN IF EXISTS gsm,
    DROP COLUMN IF EXISTS fabric,
    DROP COLUMN IF EXISTS long_description,
    DROP COLUMN IF EXISTS short_description;
