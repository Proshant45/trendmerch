-- +goose Up
ALTER TABLE users
    ADD COLUMN auth_version bigint NOT NULL DEFAULT 1 CHECK (auth_version > 0);

-- +goose Down
ALTER TABLE users DROP COLUMN IF EXISTS auth_version;
