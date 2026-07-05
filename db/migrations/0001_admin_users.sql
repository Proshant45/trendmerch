-- +goose Up
CREATE TABLE IF NOT EXISTS admin_users (
	id uuid PRIMARY KEY,
	name text NOT NULL,
	email text NOT NULL UNIQUE,
	password_hash text NOT NULL,
	role text NOT NULL,
	status text NOT NULL DEFAULT 'active',
	last_login_at timestamptz NULL,
	created_at timestamptz NOT NULL DEFAULT now(),
	updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_admin_users_role ON admin_users (role);
CREATE INDEX IF NOT EXISTS idx_admin_users_status ON admin_users (status);

-- +goose Down
DROP INDEX IF EXISTS idx_admin_users_status;
DROP INDEX IF EXISTS idx_admin_users_role;
DROP TABLE IF EXISTS admin_users;
