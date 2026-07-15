-- +goose Up
ALTER TABLE admin_permissions DROP CONSTRAINT IF EXISTS admin_permissions_permission_check;
ALTER TABLE admin_permissions ADD CONSTRAINT admin_permissions_permission_check
    CHECK(permission IN (
        'catalog.manage','inventory.adjust','orders.manage','payments.manage','promotions.manage',
        'drops.manage','drops.activate','drops.cancel','drops.finalize','drops.production.manage',
        'drops.minimum.override','drops.promise.change','drops.ready_stock.restore','refunds.manage'
    ));

INSERT INTO admin_permissions(user_id, permission)
SELECT id, permission
FROM users
CROSS JOIN (VALUES
    ('drops.manage'),
    ('drops.activate'),
    ('drops.cancel'),
    ('drops.finalize'),
    ('drops.production.manage'),
    ('drops.minimum.override'),
    ('drops.promise.change'),
    ('drops.ready_stock.restore'),
    ('refunds.manage')
) AS permissions(permission)
WHERE role = 'admin'
ON CONFLICT DO NOTHING;

INSERT INTO admin_permissions(user_id, permission)
SELECT id, 'drops.manage'
FROM users
WHERE role = 'manager'
ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM admin_permissions WHERE permission IN (
    'drops.manage','drops.activate','drops.cancel','drops.finalize',
    'drops.production.manage','drops.minimum.override','drops.promise.change',
    'drops.ready_stock.restore','refunds.manage'
);
ALTER TABLE admin_permissions DROP CONSTRAINT IF EXISTS admin_permissions_permission_check;
ALTER TABLE admin_permissions ADD CONSTRAINT admin_permissions_permission_check
    CHECK(permission IN ('catalog.manage','inventory.adjust','orders.manage','payments.manage','promotions.manage'));
