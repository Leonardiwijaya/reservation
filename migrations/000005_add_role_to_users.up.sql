ALTER TABLE users
ADD COLUMN role VARCHAR(20) NOT NULL DEFAULT 'customer';

ALTER TABLE users
ADD CONSTRAINT chk_users_role
CHECK (role IN ('admin', 'customer'));