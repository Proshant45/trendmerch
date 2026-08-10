-- +goose Up
ALTER TABLE customers
    ADD COLUMN email_normalized text,
    ADD COLUMN password_hash text,
    ADD COLUMN email_verified_at timestamptz,
    ADD COLUMN last_login_at timestamptz,
    ADD COLUMN auth_status text NOT NULL DEFAULT 'active',
    ADD COLUMN auth_version bigint NOT NULL DEFAULT 1,
    ADD CONSTRAINT customers_auth_status_check CHECK (auth_status IN ('active', 'disabled')),
    ADD CONSTRAINT customers_auth_version_check CHECK (auth_version > 0);

UPDATE customers
SET email_normalized = lower(btrim(email))
WHERE nullif(btrim(email), '') IS NOT NULL;

CREATE UNIQUE INDEX uq_customers_email_normalized
    ON customers (email_normalized)
    WHERE email_normalized IS NOT NULL;

CREATE TABLE customer_registrations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL,
    email text NOT NULL,
    email_normalized text NOT NULL,
    phone_raw text NOT NULL,
    phone_normalized text NOT NULL,
    password_hash text NOT NULL,
    expires_at timestamptz NOT NULL,
    completed_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX uq_customer_registrations_pending_email
    ON customer_registrations (email_normalized) WHERE completed_at IS NULL;
CREATE UNIQUE INDEX uq_customer_registrations_pending_phone
    ON customer_registrations (phone_normalized) WHERE completed_at IS NULL;
CREATE INDEX idx_customer_registrations_expires_at ON customer_registrations (expires_at);

CREATE TABLE customer_auth_challenges (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_id uuid REFERENCES customers(id) ON DELETE CASCADE,
    registration_id uuid REFERENCES customer_registrations(id) ON DELETE CASCADE,
    destination_normalized text NOT NULL,
    purpose text NOT NULL,
    code_digest bytea NOT NULL,
    request_ip inet,
    attempts integer NOT NULL DEFAULT 0,
    max_attempts integer NOT NULL DEFAULT 3,
    expires_at timestamptz NOT NULL,
    resend_available_at timestamptz NOT NULL,
    consumed_at timestamptz,
    invalidated_at timestamptz,
    decoy boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT customer_auth_challenges_purpose_check
        CHECK (purpose IN ('registration', 'phone_login', 'password_reset')),
    CONSTRAINT customer_auth_challenges_attempts_check CHECK (attempts >= 0),
    CONSTRAINT customer_auth_challenges_max_attempts_check CHECK (max_attempts > 0)
);
CREATE INDEX idx_customer_auth_challenges_destination_purpose
    ON customer_auth_challenges (destination_normalized, purpose, created_at DESC);
CREATE INDEX idx_customer_auth_challenges_request_ip_created
    ON customer_auth_challenges (request_ip, created_at DESC);
CREATE INDEX idx_customer_auth_challenges_expires_at ON customer_auth_challenges (expires_at);

CREATE TABLE customer_password_reset_sessions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_id uuid NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
    token_digest bytea NOT NULL UNIQUE,
    expires_at timestamptz NOT NULL,
    consumed_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_customer_password_reset_sessions_expires_at
    ON customer_password_reset_sessions (expires_at);

-- The legacy table contained plaintext SMS codes. New challenges are always digests.
DROP TABLE customer_otps;

-- +goose Down
CREATE TABLE customer_otps (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    phone_normalized text NOT NULL,
    otp_code text NOT NULL,
    expires_at timestamptz NOT NULL,
    attempts integer NOT NULL DEFAULT 0,
    verified boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_customer_otps_phone_normalized ON customer_otps (phone_normalized);
CREATE INDEX idx_customer_otps_expires_at ON customer_otps (expires_at);

DROP TABLE customer_password_reset_sessions;
DROP TABLE customer_auth_challenges;
DROP TABLE customer_registrations;
DROP INDEX uq_customers_email_normalized;
ALTER TABLE customers
    DROP CONSTRAINT customers_auth_version_check,
    DROP CONSTRAINT customers_auth_status_check,
    DROP COLUMN auth_version,
    DROP COLUMN auth_status,
    DROP COLUMN last_login_at,
    DROP COLUMN email_verified_at,
    DROP COLUMN password_hash,
    DROP COLUMN email_normalized;
