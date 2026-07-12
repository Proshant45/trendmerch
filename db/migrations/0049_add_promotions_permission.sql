-- +goose Up
ALTER TABLE admin_permissions DROP CONSTRAINT IF EXISTS admin_permissions_permission_check;
ALTER TABLE admin_permissions ADD CONSTRAINT admin_permissions_permission_check
    CHECK(permission IN ('catalog.manage','inventory.adjust','orders.manage','payments.manage','promotions.manage'));
INSERT INTO admin_permissions (user_id, permission)
SELECT id, 'promotions.manage' FROM users WHERE role = 'admin'
ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM admin_permissions WHERE permission = 'promotions.manage';
ALTER TABLE admin_permissions DROP CONSTRAINT IF EXISTS admin_permissions_permission_check;
ALTER TABLE admin_permissions ADD CONSTRAINT admin_permissions_permission_check
    CHECK(permission IN ('catalog.manage','inventory.adjust','orders.manage','payments.manage'));
