-- +goose Up
ALTER TABLE categories
    ADD COLUMN image_object_key text,
    ADD COLUMN image_url text,
    ADD COLUMN image_alt_text text;

CREATE UNIQUE INDEX idx_categories_image_object_key
    ON categories (image_object_key)
    WHERE image_object_key IS NOT NULL AND image_object_key <> '';

CREATE TABLE hero_slides (
    id                   uuid PRIMARY KEY,
    desktop_object_key   text,
    desktop_image_url    text,
    mobile_object_key    text,
    mobile_image_url     text,
    alt_text             text NOT NULL DEFAULT '',
    destination_url      text NOT NULL,
    sort_order           int NOT NULL DEFAULT 0 CHECK (sort_order >= 0),
    status               text NOT NULL DEFAULT 'inactive' CHECK (status IN ('active', 'inactive')),
    created_at           timestamptz NOT NULL DEFAULT now(),
    updated_at           timestamptz NOT NULL DEFAULT now(),
    deleted_at           timestamptz
);

CREATE INDEX idx_hero_slides_public_order
    ON hero_slides (status, sort_order, created_at)
    WHERE deleted_at IS NULL;

CREATE UNIQUE INDEX idx_hero_slides_desktop_object_key
    ON hero_slides (desktop_object_key)
    WHERE desktop_object_key IS NOT NULL AND desktop_object_key <> '';

CREATE UNIQUE INDEX idx_hero_slides_mobile_object_key
    ON hero_slides (mobile_object_key)
    WHERE mobile_object_key IS NOT NULL AND mobile_object_key <> '';

-- +goose Down
DROP TABLE IF EXISTS hero_slides;
DROP INDEX IF EXISTS idx_categories_image_object_key;
ALTER TABLE categories
    DROP COLUMN IF EXISTS image_alt_text,
    DROP COLUMN IF EXISTS image_url,
    DROP COLUMN IF EXISTS image_object_key;
