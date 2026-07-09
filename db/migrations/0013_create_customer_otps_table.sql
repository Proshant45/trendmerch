-- +goose Up
CREATE TABLE IF NOT EXISTS customer_otps (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    phone_normalized TEXT NOT NULL,
    otp_code TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    attempts INT NOT NULL DEFAULT 0,
    verified BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_customer_otps_phone_normalized ON customer_otps(phone_normalized);
CREATE INDEX idx_customer_otps_expires_at ON customer_otps(expires_at);

-- +goose Down
DROP INDEX IF EXISTS idx_customer_otps_expires_at;
DROP INDEX IF EXISTS idx_customer_otps_phone_normalized;
DROP TABLE IF EXISTS customer_otps;
