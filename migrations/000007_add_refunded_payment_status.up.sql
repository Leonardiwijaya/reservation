ALTER TABLE payments
DROP CONSTRAINT chk_payments_status;

ALTER TABLE payments
ADD CONSTRAINT chk_payments_status
CHECK (status IN ('pending', 'paid', 'failed', 'expired', 'refunded'));