-- +goose Up
CREATE TABLE admin_permissions (
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    permission text NOT NULL CHECK(permission IN ('catalog.manage','inventory.adjust','orders.manage','payments.manage')),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY(user_id, permission)
);

-- +goose Down
-- Generic option combinations cannot always be represented by the legacy
-- (product,size,color,type) identity. Refuse a lossy rollback before changing
-- any schema; operators must first migrate those variants explicitly.
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM product_variants
        GROUP BY product_id, size, color_name, tshirt_type HAVING COUNT(*) > 1
    ) THEN
        RAISE EXCEPTION 'cannot rollback ready-stock foundation: variants are not unique in the legacy identity model';
    END IF;
    IF EXISTS (
        SELECT 1 FROM product_variants
        WHERE stock_quantity < 0 OR reserved_quantity < 0 OR reserved_quantity > stock_quantity
    ) THEN
        RAISE EXCEPTION 'cannot rollback ready-stock foundation: legacy stock constraints are not satisfied';
    END IF;
END $$;

DROP TABLE IF EXISTS admin_permissions;
