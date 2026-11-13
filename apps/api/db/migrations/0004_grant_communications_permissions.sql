-- +goose Up
INSERT INTO admin_permissions(user_id, permission)
SELECT id, 'support.manage'
FROM users
WHERE status = 'active'
ON CONFLICT DO NOTHING;

INSERT INTO admin_permissions(user_id, permission)
SELECT id, 'subscribers.manage'
FROM users
WHERE role = 'admin' AND status = 'active'
ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM admin_permissions
WHERE permission IN ('support.manage', 'subscribers.manage');
