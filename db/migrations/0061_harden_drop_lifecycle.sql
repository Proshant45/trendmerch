-- +goose Up
ALTER TABLE drops
    ADD COLUMN correction_window_minutes int NOT NULL DEFAULT 1440 CHECK (correction_window_minutes > 0),
    ADD COLUMN active_terms_version int NOT NULL DEFAULT 0 CHECK (active_terms_version >= 0),
    ADD COLUMN scheduled_at timestamptz,
    ADD COLUMN activated_at timestamptz,
    ADD COLUMN closed_at timestamptz,
    ADD COLUMN finalized_at timestamptz,
    ADD COLUMN production_completed_at timestamptz,
    ADD COLUMN cancelled_at timestamptz,
    ADD COLUMN archived_at timestamptz,
    ADD COLUMN legacy_lifecycle boolean NOT NULL DEFAULT false;

ALTER TABLE products ADD COLUMN selling_mode text NOT NULL DEFAULT 'unavailable' CHECK(selling_mode IN ('ready_stock','preorder','unavailable'));
UPDATE products SET selling_mode='ready_stock' WHERE status='active';

UPDATE drops SET status = 'live' WHERE status = 'closing_soon';
UPDATE drops SET status = 'production_complete' WHERE status = 'fulfilled';
UPDATE drops SET legacy_lifecycle = true WHERE status <> 'draft';

CREATE TABLE drop_term_versions (
    id uuid PRIMARY KEY,
    drop_id uuid NOT NULL REFERENCES drops(id) ON DELETE RESTRICT,
    version int NOT NULL CHECK (version > 0),
    state text NOT NULL CHECK (state IN ('scheduled','active','superseded')),
    starts_at timestamptz NOT NULL,
    closes_at timestamptz NOT NULL,
    estimated_delivery_start date NOT NULL,
    estimated_delivery_end date NOT NULL,
    payment_rule text NOT NULL,
    correction_window_minutes int NOT NULL CHECK (correction_window_minutes > 0),
    reason text,
    actor_id uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (drop_id, version)
);

CREATE UNIQUE INDEX idx_drop_term_versions_current
    ON drop_term_versions(drop_id)
    WHERE state IN ('scheduled','active');

CREATE TABLE drop_term_products (
    id uuid PRIMARY KEY,
    term_version_id uuid NOT NULL REFERENCES drop_term_versions(id) ON DELETE RESTRICT,
    product_id uuid NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    production_minimum int NOT NULL CHECK (production_minimum > 0),
    sort_order int NOT NULL DEFAULT 0,
    featured boolean NOT NULL DEFAULT false,
    product_name_snapshot text NOT NULL,
    UNIQUE (term_version_id, product_id)
);

CREATE TABLE drop_term_variants (
    id uuid PRIMARY KEY,
    term_product_id uuid NOT NULL REFERENCES drop_term_products(id) ON DELETE RESTRICT,
    variant_id uuid NOT NULL REFERENCES product_variants(id) ON DELETE RESTRICT,
    sku_snapshot text NOT NULL,
    preorder_price int NOT NULL CHECK (preorder_price >= 0),
    required_advance int NOT NULL CHECK (required_advance >= 0 AND required_advance <= preorder_price),
    UNIQUE (term_product_id, variant_id)
);

CREATE INDEX idx_drop_term_products_product ON drop_term_products(product_id);
CREATE INDEX idx_drop_term_variants_variant ON drop_term_variants(variant_id);
CREATE INDEX idx_drops_window_worker ON drops(status, starts_at, closes_at);

-- +goose Down
DROP INDEX IF EXISTS idx_drops_window_worker;
DROP INDEX IF EXISTS idx_drop_term_variants_variant;
DROP INDEX IF EXISTS idx_drop_term_products_product;
DROP TABLE IF EXISTS drop_term_variants;
DROP TABLE IF EXISTS drop_term_products;
DROP INDEX IF EXISTS idx_drop_term_versions_current;
DROP TABLE IF EXISTS drop_term_versions;
ALTER TABLE drops
    DROP COLUMN IF EXISTS legacy_lifecycle,
    DROP COLUMN IF EXISTS archived_at,
    DROP COLUMN IF EXISTS cancelled_at,
    DROP COLUMN IF EXISTS production_completed_at,
    DROP COLUMN IF EXISTS finalized_at,
    DROP COLUMN IF EXISTS closed_at,
    DROP COLUMN IF EXISTS activated_at,
    DROP COLUMN IF EXISTS scheduled_at,
    DROP COLUMN IF EXISTS active_terms_version,
    DROP COLUMN IF EXISTS correction_window_minutes;
ALTER TABLE products DROP COLUMN IF EXISTS selling_mode;
