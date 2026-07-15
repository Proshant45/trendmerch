-- +goose Up
ALTER TABLE order_items
    ADD COLUMN drop_term_variant_id uuid REFERENCES drop_term_variants(id) ON DELETE RESTRICT,
    ADD COLUMN required_advance_snapshot int NOT NULL DEFAULT 0 CHECK (required_advance_snapshot >= 0),
    ADD COLUMN cancelled_quantity int NOT NULL DEFAULT 0 CHECK (cancelled_quantity >= 0 AND cancelled_quantity <= quantity),
    ADD COLUMN allocated_quantity int NOT NULL DEFAULT 0 CHECK (allocated_quantity >= 0 AND allocated_quantity <= quantity);

ALTER TABLE orders ADD COLUMN substitution_adjustment int NOT NULL DEFAULT 0 CHECK (substitution_adjustment <= 0);

ALTER TABLE payment_attempts
    ADD COLUMN replaces_attempt_id uuid REFERENCES payment_attempts(id) ON DELETE RESTRICT,
    ADD COLUMN correction_deadline timestamptz;
CREATE UNIQUE INDEX idx_payment_attempt_replacement ON payment_attempts(replaces_attempt_id) WHERE replaces_attempt_id IS NOT NULL;

CREATE TABLE preorder_line_cancellations (
    id uuid PRIMARY KEY,
    order_item_id uuid NOT NULL REFERENCES order_items(id) ON DELETE RESTRICT,
    quantity int NOT NULL CHECK (quantity > 0),
    reason text NOT NULL,
    actor_type text NOT NULL CHECK (actor_type IN ('customer','admin','system')),
    actor_id uuid,
    idempotency_key text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE preorder_cancellation_requests (
    id uuid PRIMARY KEY,
    order_id uuid NOT NULL REFERENCES orders(id) ON DELETE RESTRICT,
    status text NOT NULL CHECK (status IN ('pending','approved','rejected','superseded')),
    reason text NOT NULL,
    actor_type text NOT NULL CHECK (actor_type IN ('customer','admin','system')),
    actor_id uuid,
    resolved_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX idx_preorder_cancellation_request_pending ON preorder_cancellation_requests(order_id) WHERE status='pending';

CREATE TABLE refund_obligations (
    id uuid PRIMARY KEY,
    order_id uuid NOT NULL REFERENCES orders(id) ON DELETE RESTRICT,
    source_type text NOT NULL,
    source_id uuid NOT NULL,
    amount int NOT NULL CHECK (amount > 0),
    settled_amount int NOT NULL DEFAULT 0 CHECK (settled_amount >= 0 AND settled_amount <= amount),
    status text NOT NULL CHECK (status IN ('due','partially_settled','settled','waived')),
    reason text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE(source_type, source_id)
);
CREATE INDEX idx_refund_obligations_status ON refund_obligations(status, created_at);

CREATE TABLE vendors (
    id uuid PRIMARY KEY,
    code text NOT NULL UNIQUE,
    name text NOT NULL,
    contact_name text,
    phone text,
    email text,
    notes text,
    active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE production_plans (
    id uuid PRIMARY KEY,
    drop_id uuid NOT NULL REFERENCES drops(id) ON DELETE RESTRICT,
    term_version_id uuid NOT NULL REFERENCES drop_term_versions(id) ON DELETE RESTRICT,
    version int NOT NULL CHECK (version > 0),
    status text NOT NULL CHECK (status IN ('active','superseded')),
    reason text,
    actor_id uuid REFERENCES users(id) ON DELETE SET NULL,
    idempotency_key text NOT NULL UNIQUE,
    request_hash text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE(drop_id, version)
);
CREATE UNIQUE INDEX idx_production_plans_active ON production_plans(drop_id) WHERE status='active';

CREATE TABLE production_plan_items (
    id uuid PRIMARY KEY,
    production_plan_id uuid NOT NULL REFERENCES production_plans(id) ON DELETE RESTRICT,
    drop_term_variant_id uuid NOT NULL REFERENCES drop_term_variants(id) ON DELETE RESTRICT,
    quantity int NOT NULL CHECK (quantity >= 0),
    minimum_decision text NOT NULL CHECK (minimum_decision IN ('met','approved_below_minimum')),
    source_price int NOT NULL CHECK (source_price >= 0),
    source_required_advance int NOT NULL CHECK (source_required_advance >= 0),
    UNIQUE(production_plan_id, drop_term_variant_id)
);

CREATE TABLE production_allocations (
    id uuid PRIMARY KEY,
    production_plan_item_id uuid NOT NULL REFERENCES production_plan_items(id) ON DELETE RESTRICT,
    order_item_id uuid NOT NULL REFERENCES order_items(id) ON DELETE RESTRICT,
    committed_quantity int NOT NULL CHECK (committed_quantity > 0),
    accepted_quantity int NOT NULL DEFAULT 0 CHECK (accepted_quantity >= 0 AND accepted_quantity <= committed_quantity),
    cancelled_quantity int NOT NULL DEFAULT 0 CHECK (cancelled_quantity >= 0 AND cancelled_quantity <= committed_quantity),
    priority_at timestamptz NOT NULL,
    UNIQUE(production_plan_item_id, order_item_id)
);

CREATE TABLE production_batches (
    id uuid PRIMARY KEY,
    batch_number text NOT NULL UNIQUE,
    drop_id uuid NOT NULL REFERENCES drops(id) ON DELETE RESTRICT,
    production_plan_id uuid NOT NULL REFERENCES production_plans(id) ON DELETE RESTRICT,
    vendor_id uuid NOT NULL REFERENCES vendors(id) ON DELETE RESTRICT,
    replaces_batch_id uuid REFERENCES production_batches(id) ON DELETE RESTRICT,
    status text NOT NULL CHECK (status IN ('draft','started','completed','failed','cancelled')),
    reason text,
    started_at timestamptz,
    completed_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE production_batch_items (
    id uuid PRIMARY KEY,
    production_batch_id uuid NOT NULL REFERENCES production_batches(id) ON DELETE RESTRICT,
    production_plan_item_id uuid NOT NULL REFERENCES production_plan_items(id) ON DELETE RESTRICT,
    committed_quantity int NOT NULL CHECK (committed_quantity > 0),
    accepted_quantity int NOT NULL DEFAULT 0 CHECK (accepted_quantity >= 0),
    rejected_quantity int NOT NULL DEFAULT 0 CHECK (rejected_quantity >= 0),
    surplus_quantity int NOT NULL DEFAULT 0 CHECK (surplus_quantity >= 0),
    UNIQUE(production_batch_id, production_plan_item_id)
);

CREATE TABLE production_batch_commands (
    id uuid PRIMARY KEY,
    production_batch_id uuid NOT NULL REFERENCES production_batches(id) ON DELETE RESTRICT,
    operation text NOT NULL,
    idempotency_key text NOT NULL UNIQUE,
    request_hash text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE production_shortages (
    id uuid PRIMARY KEY,
    production_batch_item_id uuid NOT NULL UNIQUE REFERENCES production_batch_items(id) ON DELETE RESTRICT,
    production_plan_item_id uuid NOT NULL REFERENCES production_plan_items(id) ON DELETE RESTRICT,
    quantity int NOT NULL CHECK (quantity > 0),
    resolved_quantity int NOT NULL DEFAULT 0 CHECK (resolved_quantity >= 0 AND resolved_quantity <= quantity),
    status text NOT NULL CHECK (status IN ('open','resolved','cancelled')),
    created_at timestamptz NOT NULL DEFAULT now(),
    resolved_at timestamptz
);
CREATE INDEX idx_production_shortages_open ON production_shortages(production_plan_item_id,created_at) WHERE status='open';

CREATE TABLE production_substitutions (
    id uuid PRIMARY KEY,
    production_allocation_id uuid NOT NULL REFERENCES production_allocations(id) ON DELETE RESTRICT,
    replacement_variant_id uuid REFERENCES product_variants(id) ON DELETE RESTRICT,
    quantity int NOT NULL CHECK (quantity > 0),
    decision text NOT NULL CHECK (decision IN ('pending','accepted','wait_replacement','cancelled','expired')),
    price_adjustment int NOT NULL DEFAULT 0,
    contact_evidence text NOT NULL,
    reason text NOT NULL,
    deadline timestamptz NOT NULL,
    idempotency_key text NOT NULL UNIQUE,
    request_hash text NOT NULL,
    decided_by uuid REFERENCES users(id) ON DELETE SET NULL,
    decided_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE production_substitution_decisions (
    id uuid PRIMARY KEY,
    substitution_id uuid NOT NULL REFERENCES production_substitutions(id) ON DELETE RESTRICT,
    idempotency_key text NOT NULL UNIQUE,
    request_hash text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE customer_notices (
    id uuid PRIMARY KEY,
    outbox_event_id uuid NOT NULL REFERENCES outbox_events(id) ON DELETE RESTRICT,
    customer_id uuid REFERENCES customers(id) ON DELETE SET NULL,
    order_id uuid REFERENCES orders(id) ON DELETE SET NULL,
    drop_id uuid REFERENCES drops(id) ON DELETE SET NULL,
    event_type text NOT NULL,
    channel text NOT NULL CHECK (channel IN ('sms','email')),
    destination text NOT NULL,
    payload jsonb NOT NULL,
    status text NOT NULL CHECK (status IN ('pending','processing','delivered','failed','dead')),
    attempt_count int NOT NULL DEFAULT 0,
    next_attempt_at timestamptz NOT NULL DEFAULT now(),
    last_error text,
    delivered_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX idx_customer_notice_event_destination ON customer_notices(outbox_event_id,channel,destination);
CREATE INDEX idx_customer_notices_due ON customer_notices(next_attempt_at) WHERE status IN ('pending','failed');

ALTER TABLE coupons
    ADD COLUMN eligible_order_types text[] NOT NULL DEFAULT ARRAY['ready_stock']::text[],
    ADD COLUMN reduces_required_advance boolean NOT NULL DEFAULT false;
CREATE TABLE coupon_drop_scopes (
    coupon_id uuid NOT NULL REFERENCES coupons(id) ON DELETE CASCADE,
    drop_id uuid NOT NULL REFERENCES drops(id) ON DELETE CASCADE,
    PRIMARY KEY(coupon_id, drop_id)
);
CREATE TABLE coupon_product_scopes (
    coupon_id uuid NOT NULL REFERENCES coupons(id) ON DELETE CASCADE,
    product_id uuid NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    PRIMARY KEY(coupon_id, product_id)
);

-- +goose Down
DROP TABLE IF EXISTS coupon_product_scopes;
DROP TABLE IF EXISTS coupon_drop_scopes;
ALTER TABLE coupons DROP COLUMN IF EXISTS reduces_required_advance, DROP COLUMN IF EXISTS eligible_order_types;
DROP INDEX IF EXISTS idx_customer_notices_due;
DROP INDEX IF EXISTS idx_customer_notice_event_destination;
DROP TABLE IF EXISTS customer_notices;
DROP TABLE IF EXISTS production_substitution_decisions;
DROP TABLE IF EXISTS production_substitutions;
DROP INDEX IF EXISTS idx_production_shortages_open;
DROP TABLE IF EXISTS production_shortages;
DROP TABLE IF EXISTS production_batch_commands;
DROP TABLE IF EXISTS production_batch_items;
DROP TABLE IF EXISTS production_batches;
DROP TABLE IF EXISTS production_allocations;
DROP TABLE IF EXISTS production_plan_items;
DROP INDEX IF EXISTS idx_production_plans_active;
DROP TABLE IF EXISTS production_plans;
DROP TABLE IF EXISTS vendors;
DROP INDEX IF EXISTS idx_refund_obligations_status;
DROP TABLE IF EXISTS refund_obligations;
DROP INDEX IF EXISTS idx_preorder_cancellation_request_pending;
DROP TABLE IF EXISTS preorder_cancellation_requests;
DROP TABLE IF EXISTS preorder_line_cancellations;
ALTER TABLE order_items DROP COLUMN IF EXISTS allocated_quantity, DROP COLUMN IF EXISTS cancelled_quantity, DROP COLUMN IF EXISTS required_advance_snapshot, DROP COLUMN IF EXISTS drop_term_variant_id;
ALTER TABLE orders DROP COLUMN IF EXISTS substitution_adjustment;
DROP INDEX IF EXISTS idx_payment_attempt_replacement;
ALTER TABLE payment_attempts DROP COLUMN IF EXISTS correction_deadline, DROP COLUMN IF EXISTS replaces_attempt_id;
