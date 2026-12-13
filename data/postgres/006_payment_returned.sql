-- 006: returned payouts (ADR-0014). payments-gateway marks a settled payout RETURNED when ClearRiver
-- reports that the receiving bank sent it back. Re-issue is a new row under a new idempotency key.

ALTER TABLE claims.payment DROP CONSTRAINT IF EXISTS payment_status_check;
ALTER TABLE claims.payment ADD CONSTRAINT payment_status_check
    CHECK (status IN ('PENDING','SENT','SETTLED','FAILED','RETURNED'));

ALTER TABLE claims.payment ADD COLUMN IF NOT EXISTS returned_at timestamptz;

CREATE INDEX IF NOT EXISTS ix_payment_bank_reference ON claims.payment (bank_reference);

COMMENT ON COLUMN claims.payment.returned_at IS 'Set by payments-gateway internal/returns when the bank returns the payout.';
