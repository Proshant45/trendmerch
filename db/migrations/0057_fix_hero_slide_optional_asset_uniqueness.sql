-- +goose Up
-- Older environments may have unconditional unique constraints created for
-- optional asset keys. Empty strings must be reusable; only real object keys
-- need to be unique.
ALTER TABLE hero_slides
    DROP CONSTRAINT IF EXISTS hero_slides_desktop_object_key_key,
    DROP CONSTRAINT IF EXISTS hero_slides_mobile_object_key_key;

DROP INDEX IF EXISTS hero_slides_desktop_object_key_key;
DROP INDEX IF EXISTS hero_slides_mobile_object_key_key;

CREATE UNIQUE INDEX IF NOT EXISTS idx_hero_slides_desktop_object_key
    ON hero_slides (desktop_object_key)
    WHERE desktop_object_key IS NOT NULL AND desktop_object_key <> '';

CREATE UNIQUE INDEX IF NOT EXISTS idx_hero_slides_mobile_object_key
    ON hero_slides (mobile_object_key)
    WHERE mobile_object_key IS NOT NULL AND mobile_object_key <> '';

-- +goose Down
DROP INDEX IF EXISTS idx_hero_slides_mobile_object_key;
DROP INDEX IF EXISTS idx_hero_slides_desktop_object_key;
