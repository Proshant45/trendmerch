-- +goose Up
CREATE TABLE business_profiles (
    id                  uuid PRIMARY KEY,
    trading_name        text NOT NULL,
    legal_name          text,
    address             text NOT NULL,
    phone               text NOT NULL,
    email               text,
    logo_url            text,
    currency            text NOT NULL DEFAULT 'BDT' CHECK (currency = 'BDT'),
    timezone            text NOT NULL DEFAULT 'Asia/Dhaka' CHECK (timezone = 'Asia/Dhaka'),
    tax_identifier      text,
    tax_invoice_enabled boolean NOT NULL DEFAULT false,
    created_at          timestamptz NOT NULL DEFAULT now(),
    updated_at          timestamptz NOT NULL DEFAULT now(),
    CHECK (length(btrim(trading_name)) > 0),
    CHECK (length(btrim(address)) > 0),
    CHECK (length(btrim(phone)) > 0)
);

CREATE UNIQUE INDEX business_profiles_singleton ON business_profiles ((true));

ALTER TABLE orders
    ADD COLUMN billing_name text,
    ADD COLUMN billing_address text;

CREATE TABLE financial_document_counters (
    document_type text NOT NULL,
    document_year int NOT NULL,
    last_value bigint NOT NULL CHECK (last_value > 0),
    PRIMARY KEY (document_type, document_year)
);

CREATE TABLE financial_documents (
    id                  uuid PRIMARY KEY,
    order_id            uuid NOT NULL REFERENCES orders(id) ON DELETE RESTRICT,
    payment_id          uuid REFERENCES payments(id) ON DELETE RESTRICT,
    parent_document_id  uuid REFERENCES financial_documents(id) ON DELETE RESTRICT,
    document_number     text NOT NULL UNIQUE,
    document_type       text NOT NULL CHECK (document_type IN ('invoice','receipt','credit_note','refund_receipt')),
    status              text NOT NULL CHECK (status IN ('due','partially_paid','paid','partially_credited','credited','issued','void','reversed')),
    currency            text NOT NULL DEFAULT 'BDT' CHECK (currency = 'BDT'),
    amount              int NOT NULL CHECK (amount >= 0),
    reason              text,
    snapshot            jsonb NOT NULL,
    content_hash        text NOT NULL,
    template_version    text NOT NULL,
    idempotency_key     text NOT NULL UNIQUE,
    issued_at           timestamptz NOT NULL,
    voided_at           timestamptz,
    reversed_at         timestamptz,
    created_at          timestamptz NOT NULL DEFAULT now(),
    updated_at          timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX financial_documents_one_invoice_per_order
    ON financial_documents (order_id) WHERE document_type = 'invoice';
CREATE UNIQUE INDEX financial_documents_one_receipt_per_payment
    ON financial_documents (payment_id)
    WHERE payment_id IS NOT NULL AND document_type IN ('receipt','refund_receipt');
CREATE INDEX financial_documents_order_issued
    ON financial_documents (order_id, issued_at, id);
CREATE INDEX financial_documents_parent
    ON financial_documents (parent_document_id) WHERE parent_document_id IS NOT NULL;

CREATE TABLE financial_document_events (
    id                  uuid PRIMARY KEY,
    document_id         uuid NOT NULL REFERENCES financial_documents(id) ON DELETE RESTRICT,
    event_type          text NOT NULL,
    from_status         text,
    to_status           text NOT NULL,
    reason              text,
    actor_type          text NOT NULL CHECK (actor_type IN ('customer','admin','system','courier')),
    actor_id            uuid,
    occurred_at         timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX financial_document_events_document
    ON financial_document_events (document_id, occurred_at, id);

ALTER TABLE payments
    DROP CONSTRAINT payments_kind_check,
    ADD CONSTRAINT payments_kind_check CHECK (kind IN ('payment','refund','courier_payout'));

ALTER TABLE payments
    ADD COLUMN settlement_stage text CHECK (settlement_stage IS NULL OR settlement_stage IN ('customer_collected','courier_paid_out'));

-- +goose Down
ALTER TABLE orders
    DROP COLUMN IF EXISTS billing_address,
    DROP COLUMN IF EXISTS billing_name;
ALTER TABLE payments DROP COLUMN IF EXISTS settlement_stage;
ALTER TABLE payments
    DROP CONSTRAINT payments_kind_check,
    ADD CONSTRAINT payments_kind_check CHECK (kind IN ('payment','refund'));
DROP INDEX IF EXISTS financial_document_events_document;
DROP TABLE IF EXISTS financial_document_events;
DROP INDEX IF EXISTS financial_documents_parent;
DROP INDEX IF EXISTS financial_documents_order_issued;
DROP INDEX IF EXISTS financial_documents_one_receipt_per_payment;
DROP INDEX IF EXISTS financial_documents_one_invoice_per_order;
DROP TABLE IF EXISTS financial_documents;
DROP TABLE IF EXISTS financial_document_counters;
DROP INDEX IF EXISTS business_profiles_singleton;
DROP TABLE IF EXISTS business_profiles;
