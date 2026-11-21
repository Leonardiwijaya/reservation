ALTER TABLE payments
DROP CONSTRAINT fk_payments_refunded_by;

ALTER TABLE payments
DROP COLUMN refunded_by;