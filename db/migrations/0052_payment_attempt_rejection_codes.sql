-- +goose Up
ALTER TABLE payment_attempts ADD COLUMN rejection_note text;

-- Backfill any pre-existing free-text rejection_reason values into 'other'
-- with the original text preserved in rejection_note. Must run before the
-- CHECK constraint is added so the constraint satisfies existing rows.
UPDATE payment_attempts
SET rejection_note = rejection_reason,
    rejection_reason = 'other'
WHERE rejection_reason IS NOT NULL
  AND rejection_reason NOT IN (
      'wrong_amount',
      'transaction_not_found',
      'sender_phone_mismatch',
      'duplicate_payment',
      'suspected_fraud',
      'expired_window',
      'other'
  );

ALTER TABLE payment_attempts
    ADD CONSTRAINT payment_attempts_rejection_reason_check
        CHECK (rejection_reason IS NULL OR rejection_reason IN (
            'wrong_amount',
            'transaction_not_found',
            'sender_phone_mismatch',
            'duplicate_payment',
            'suspected_fraud',
            'expired_window',
            'other'
        ));

-- +goose Down
ALTER TABLE payment_attempts
    DROP CONSTRAINT IF EXISTS payment_attempts_rejection_reason_check,
    DROP COLUMN IF EXISTS rejection_note;