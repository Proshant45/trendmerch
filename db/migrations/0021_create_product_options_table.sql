-- +goose Up
CREATE TABLE product_options (
    id uuid PRIMARY KEY,
    product_id uuid NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    name text NOT NULL,
    presentation_type text NOT NULL DEFAULT 'text' CHECK (presentation_type IN ('text', 'color', 'image')),
    sort_order int NOT NULL DEFAULT 0,
    active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE(product_id, name)
);

-- +goose Down
DROP TABLE IF EXISTS product_options;
