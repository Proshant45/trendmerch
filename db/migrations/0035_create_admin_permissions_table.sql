-- +goose Up
CREATE TABLE admin_permissions (
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    permission text NOT NULL CHECK(permission IN ('catalog.manage','inventory.adjust','orders.manage','payments.manage')),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY(user_id, permission)
);

-- +goose Down
DROP TABLE IF EXISTS admin_permissions;
