-- +goose Up
CREATE EXTENSION IF NOT EXISTS pg_trgm WITH SCHEMA public;

CREATE INDEX products_name_trgm ON products USING gin (lower(name) gin_trgm_ops);
CREATE INDEX products_description_trgm ON products USING gin (lower(COALESCE(description,'')) gin_trgm_ops);
CREATE INDEX categories_name_trgm ON categories USING gin (lower(name) gin_trgm_ops);
CREATE INDEX storefront_collections_name_trgm ON storefront_collections USING gin (lower(name) gin_trgm_ops);

CREATE TABLE storefront_search_events (
 id uuid PRIMARY KEY,
 event_type text NOT NULL CHECK (event_type IN ('submitted','suggestion_selected','result_selected')),
 raw_query text NOT NULL,
 normalized_query text NOT NULL,
 source text NOT NULL CHECK (source IN ('navbar','shop')),
 result_count integer NOT NULL DEFAULT 0 CHECK (result_count >= 0),
 category_slug text NULL,
 sort text NULL,
 selected_type text NULL,
 selected_slug text NULL,
 occurred_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX storefront_search_events_retention ON storefront_search_events(occurred_at);

CREATE TABLE storefront_search_query_daily (
 day date NOT NULL,
 normalized_query text NOT NULL,
 source text NOT NULL CHECK (source IN ('navbar','shop')),
 submitted_count integer NOT NULL DEFAULT 0,
 selection_count integer NOT NULL DEFAULT 0,
 zero_result_count integer NOT NULL DEFAULT 0,
 PRIMARY KEY(day,normalized_query,source)
);

-- +goose Down
DROP TABLE storefront_search_query_daily;
DROP TABLE storefront_search_events;
DROP INDEX storefront_collections_name_trgm;
DROP INDEX categories_name_trgm;
DROP INDEX products_description_trgm;
DROP INDEX products_name_trgm;
DROP EXTENSION IF EXISTS pg_trgm;
