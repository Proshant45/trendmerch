-- +goose Up
CREATE TABLE categories (
    id          uuid PRIMARY KEY,
    name        text NOT NULL,
    slug        text NOT NULL UNIQUE,
    description text,
    sort_order  int NOT NULL DEFAULT 0,
    status      text NOT NULL DEFAULT 'active',
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    deleted_at  timestamptz
);

CREATE INDEX idx_categories_status ON categories (status);
CREATE INDEX idx_categories_slug ON categories (slug);
CREATE INDEX idx_categories_deleted_at ON categories (deleted_at);

-- +goose Down
DROP INDEX IF EXISTS idx_categories_deleted_at;
DROP INDEX IF EXISTS idx_categories_slug;
DROP INDEX IF EXISTS idx_categories_status;
DROP TABLE IF EXISTS categories;
