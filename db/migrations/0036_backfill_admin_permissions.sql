-- +goose Up
INSERT INTO admin_permissions (user_id, permission)
SELECT users.id, permissions.permission
FROM users
CROSS JOIN LATERAL (
    SELECT unnest(
        CASE users.role
            WHEN 'admin' THEN ARRAY[
                'catalog.manage',
                'inventory.adjust',
                'orders.manage',
                'payments.manage'
            ]::text[]
            WHEN 'manager' THEN ARRAY[
                'catalog.manage',
                'orders.manage'
            ]::text[]
            ELSE ARRAY[]::text[]
        END
    ) AS permission
) permissions
WHERE users.status = 'active'
ON CONFLICT (user_id, permission) DO NOTHING;

-- +goose Down
DELETE FROM admin_permissions
WHERE permission IN (
    'catalog.manage',
    'inventory.adjust',
    'orders.manage',
    'payments.manage'
);
