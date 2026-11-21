ALTER TABLE payments
ADD COLUMN refunded_by UUID;

ALTER TABLE payments
ADD CONSTRAINT fk_payments_refunded_by
FOREIGN KEY (refunded_by)
REFERENCES users(id)
ON DELETE RESTRICT;