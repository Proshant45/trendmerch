-- +goose Up
CREATE TABLE inventory_locations (
    id uuid PRIMARY KEY,
    code text NOT NULL UNIQUE,
    name text NOT NULL,
    active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
INSERT INTO inventory_locations(id, code, name) VALUES ('00000000-0000-0000-0000-000000000001', 'main', 'Main');

-- +goose Down
DROP TABLE IF EXISTS inventory_locations;
