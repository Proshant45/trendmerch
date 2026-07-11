-- +goose Up
ALTER TABLE categories ADD COLUMN parent_category_id uuid REFERENCES categories(id) ON DELETE RESTRICT;
CREATE INDEX idx_categories_parent ON categories(parent_category_id);

-- +goose Down
DROP INDEX IF EXISTS idx_categories_parent;
ALTER TABLE categories DROP COLUMN IF EXISTS parent_category_id;
