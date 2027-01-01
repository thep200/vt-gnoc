-- source tells which authenticator owns an account: 'local' (password in this table) or 'ldap'.
ALTER TABLE users ADD COLUMN IF NOT EXISTS source VARCHAR(20) NOT NULL DEFAULT 'local';
