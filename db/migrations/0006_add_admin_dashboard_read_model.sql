-- +goose Up
ALTER TABLE admin_permissions DROP CONSTRAINT admin_permissions_permission_check;
ALTER TABLE admin_permissions ADD CONSTRAINT admin_permissions_permission_check CHECK (permission = ANY (ARRAY[
  'catalog.manage',
  'inventory.adjust',
  'orders.manage',
  'payments.manage',
  'promotions.manage',
  'drops.manage',
  'drops.activate',
  'drops.cancel',
  'drops.finalize',
  'drops.production.manage',
  'drops.minimum.override',
  'drops.promise.change',
  'drops.ready_stock.restore',
  'refunds.manage',
  'subscribers.manage',
  'support.manage',
  'dashboard.finance.view'
]));

INSERT INTO admin_permissions(user_id, permission)
SELECT id, 'dashboard.finance.view'
FROM users
WHERE role = 'admin' AND status = 'active'
ON CONFLICT DO NOTHING;

CREATE INDEX idx_orders_confirmed_at
  ON orders(confirmed_at)
  WHERE confirmed_at IS NOT NULL AND order_status <> 'cancelled';

CREATE INDEX idx_payments_created_at_settled
  ON payments(created_at)
  WHERE (kind = 'payment' AND method <> 'cod' AND status IN ('verified','completed'))
     OR (kind = 'courier_payout' AND status = 'completed')
     OR (kind = 'refund' AND status = 'completed');

CREATE INDEX idx_deliveries_dispatched_at
  ON deliveries(dispatched_at)
  WHERE dispatched_at IS NOT NULL;

CREATE INDEX idx_returns_inspected_updated_at
  ON returns(updated_at)
  WHERE status = 'inspected';

-- +goose Down
DROP INDEX IF EXISTS idx_returns_inspected_updated_at;
DROP INDEX IF EXISTS idx_deliveries_dispatched_at;
DROP INDEX IF EXISTS idx_payments_created_at_settled;
DROP INDEX IF EXISTS idx_orders_confirmed_at;

DELETE FROM admin_permissions WHERE permission = 'dashboard.finance.view';

ALTER TABLE admin_permissions DROP CONSTRAINT admin_permissions_permission_check;
ALTER TABLE admin_permissions ADD CONSTRAINT admin_permissions_permission_check CHECK (permission = ANY (ARRAY[
  'catalog.manage',
  'inventory.adjust',
  'orders.manage',
  'payments.manage',
  'promotions.manage',
  'drops.manage',
  'drops.activate',
  'drops.cancel',
  'drops.finalize',
  'drops.production.manage',
  'drops.minimum.override',
  'drops.promise.change',
  'drops.ready_stock.restore',
  'refunds.manage',
  'subscribers.manage',
  'support.manage'
]));
