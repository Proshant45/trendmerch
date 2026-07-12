-- +goose Up
CREATE TABLE coupons (
    id                  uuid PRIMARY KEY,
    code                text NOT NULL UNIQUE,
    discount_type       text NOT NULL CHECK(discount_type IN ('percentage','fixed','free_shipping')),
    value               int NOT NULL CHECK(value >= 0),
    max_discount        int CHECK(max_discount IS NULL OR max_discount >= 0),
    minimum_subtotal    int NOT NULL DEFAULT 0 CHECK(minimum_subtotal >= 0),
    starts_at           timestamptz,
    ends_at             timestamptz,
    usage_limit         int CHECK(usage_limit IS NULL OR usage_limit > 0),
    per_customer_limit  int CHECK(per_customer_limit IS NULL OR per_customer_limit > 0),
    active              boolean NOT NULL DEFAULT true,
    created_at          timestamptz NOT NULL DEFAULT now(),
    updated_at          timestamptz NOT NULL DEFAULT now(),
    CHECK(ends_at IS NULL OR starts_at IS NULL OR ends_at > starts_at),
    CHECK(discount_type <> 'percentage' OR value BETWEEN 1 AND 100),
    CHECK(discount_type <> 'fixed' OR value > 0),
    CHECK(discount_type <> 'free_shipping' OR value = 0)
);

ALTER TABLE orders
    ADD COLUMN coupon_id uuid REFERENCES coupons(id) ON DELETE SET NULL,
    ADD COLUMN coupon_code text,
    ADD COLUMN coupon_type text,
    ADD COLUMN coupon_discount int NOT NULL DEFAULT 0 CHECK(coupon_discount >= 0),
    ADD COLUMN coupon_shipping_discount int NOT NULL DEFAULT 0 CHECK(coupon_shipping_discount >= 0);

CREATE INDEX idx_coupons_active_window ON coupons(active, starts_at, ends_at);
CREATE INDEX idx_orders_coupon_id ON orders(coupon_id);

CREATE TABLE coupon_redemptions (
    id          uuid PRIMARY KEY,
    coupon_id   uuid NOT NULL REFERENCES coupons(id) ON DELETE RESTRICT,
    order_id    uuid NOT NULL UNIQUE REFERENCES orders(id) ON DELETE RESTRICT,
    customer_id uuid NOT NULL REFERENCES customers(id) ON DELETE RESTRICT,
    code        text NOT NULL,
    discount    int NOT NULL DEFAULT 0 CHECK(discount >= 0),
    shipping_discount int NOT NULL DEFAULT 0 CHECK(shipping_discount >= 0),
    created_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE(coupon_id, customer_id, order_id)
);

CREATE INDEX idx_coupon_redemptions_customer ON coupon_redemptions(coupon_id, customer_id);

-- +goose Down
DROP INDEX IF EXISTS idx_coupon_redemptions_customer;
DROP TABLE IF EXISTS coupon_redemptions;
DROP INDEX IF EXISTS idx_orders_coupon_id;
DROP INDEX IF EXISTS idx_coupons_active_window;
ALTER TABLE orders
    DROP COLUMN IF EXISTS coupon_shipping_discount,
    DROP COLUMN IF EXISTS coupon_discount,
    DROP COLUMN IF EXISTS coupon_type,
    DROP COLUMN IF EXISTS coupon_code,
    DROP COLUMN IF EXISTS coupon_id;
DROP TABLE IF EXISTS coupons;
