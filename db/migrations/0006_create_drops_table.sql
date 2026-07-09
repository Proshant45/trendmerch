-- +goose Up
CREATE TABLE drops (
    id                          uuid PRIMARY KEY,
    code                        text NOT NULL UNIQUE,
    name                        text NOT NULL,
    slug                        text NOT NULL UNIQUE,
    theme                       text,
    description                 text,
    status                      text NOT NULL DEFAULT 'draft',
    starts_at                   timestamptz,
    closes_at                   timestamptz,
    estimated_production_start  date,
    estimated_delivery_start    date,
    estimated_delivery_end      date,
    payment_rule                text NOT NULL DEFAULT 'advance_required',
    advance_amount_bdt          int CHECK (advance_amount_bdt IS NULL OR advance_amount_bdt >= 0),
    minimum_order_threshold     int CHECK (minimum_order_threshold IS NULL OR minimum_order_threshold > 0),
    social_post_url             text,
    created_at                  timestamptz NOT NULL DEFAULT now(),
    updated_at                  timestamptz NOT NULL DEFAULT now(),
    CHECK (closes_at IS NULL OR starts_at IS NULL OR closes_at > starts_at),
    CHECK (estimated_delivery_end IS NULL OR estimated_delivery_start IS NULL OR estimated_delivery_end >= estimated_delivery_start)
);

CREATE INDEX idx_drops_status ON drops (status);
CREATE INDEX idx_drops_starts_at ON drops (starts_at);
CREATE INDEX idx_drops_closes_at ON drops (closes_at);

-- +goose Down
DROP INDEX IF EXISTS idx_drops_closes_at;
DROP INDEX IF EXISTS idx_drops_starts_at;
DROP INDEX IF EXISTS idx_drops_status;
DROP TABLE IF EXISTS drops;
