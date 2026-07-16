-- +goose Up
CREATE TABLE storefront_collections (
    id          uuid PRIMARY KEY,
    name        text NOT NULL CHECK (length(btrim(name)) > 0),
    slug        text NOT NULL UNIQUE CHECK (length(btrim(slug)) > 0),
    description text NOT NULL DEFAULT '',
    status      text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'active', 'archived')),
    starts_at   timestamptz,
    ends_at     timestamptz,
    published_at timestamptz,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    CHECK (ends_at IS NULL OR starts_at IS NULL OR ends_at > starts_at)
);

CREATE TABLE storefront_collection_products (
    collection_id uuid NOT NULL REFERENCES storefront_collections(id) ON DELETE CASCADE,
    product_id    uuid NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    sort_order    int NOT NULL DEFAULT 0 CHECK (sort_order >= 0),
    created_at    timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (collection_id, product_id)
);

CREATE INDEX idx_storefront_collection_products_order
    ON storefront_collection_products(collection_id, sort_order, created_at);

CREATE TABLE homepage_sections (
    id            uuid PRIMARY KEY,
    kind          text NOT NULL CHECK (kind IN ('categories', 'new_arrivals', 'on_sale', 'trending_now', 'active_drop', 'fresh_formats', 'curated_collection')),
    collection_id uuid REFERENCES storefront_collections(id) ON DELETE CASCADE,
    title         text NOT NULL CHECK (length(btrim(title)) > 0),
    description   text NOT NULL DEFAULT '',
    action_label  text NOT NULL DEFAULT '',
    enabled       boolean NOT NULL DEFAULT true,
    sort_order    int NOT NULL DEFAULT 0 CHECK (sort_order >= 0),
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now(),
    CHECK ((kind = 'curated_collection') = (collection_id IS NOT NULL))
);

CREATE UNIQUE INDEX idx_homepage_sections_builtin_kind
    ON homepage_sections(kind) WHERE kind <> 'curated_collection';
CREATE UNIQUE INDEX idx_homepage_sections_collection
    ON homepage_sections(collection_id) WHERE collection_id IS NOT NULL;
CREATE INDEX idx_homepage_sections_order ON homepage_sections(sort_order, created_at);

INSERT INTO homepage_sections (id, kind, title, description, action_label, sort_order)
VALUES
    (gen_random_uuid(), 'categories', 'Shop by category', '', 'All categories', 0),
    (gen_random_uuid(), 'new_arrivals', 'New arrivals', 'The latest ready-stock merchandise, available for dispatch after confirmation.', 'View new arrivals', 10),
    (gen_random_uuid(), 'on_sale', 'On sale', 'Current offers on ready-stock merchandise, with sale prices shown before you choose an option.', 'Shop all offers', 20),
    (gen_random_uuid(), 'trending_now', 'Trending now', 'Featured merchandise selected from the ideas and formats getting attention right now.', 'Explore featured products', 30),
    (gen_random_uuid(), 'active_drop', 'Current drop', 'A limited preorder campaign with a clear closing date and fulfilment promise.', 'View drop status', 40),
    (gen_random_uuid(), 'fresh_formats', 'Fresh formats, familiar ideas', 'New physical expressions of the concepts people asked us to bring back.', 'View all stock', 50);

-- +goose Down
DROP INDEX IF EXISTS idx_homepage_sections_order;
DROP INDEX IF EXISTS idx_homepage_sections_collection;
DROP INDEX IF EXISTS idx_homepage_sections_builtin_kind;
DROP TABLE IF EXISTS homepage_sections;
DROP INDEX IF EXISTS idx_storefront_collection_products_order;
DROP TABLE IF EXISTS storefront_collection_products;
DROP TABLE IF EXISTS storefront_collections;
