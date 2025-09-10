-- drop in reverse order of creation to avoid dependency errors

-- refresh_tokens
DROP INDEX IF EXISTS idx_refresh_tokens_expires_at;
DROP INDEX IF EXISTS ux_refresh_tokens_hash;
DROP INDEX IF EXISTS idx_refresh_tokens_user;
DROP TABLE IF EXISTS refresh_tokens;

-- users
DROP TRIGGER IF EXISTS set_updated_at ON users;
DROP FUNCTION IF EXISTS trg_set_updated_at;
DROP INDEX IF EXISTS idx_users_role_active;
DROP INDEX IF EXISTS ux_users_email_lower;
DROP TABLE IF EXISTS users;

-- extension (optional: usually you don’t drop shared extensions, 
-- but if you want full rollback parity, include it)
DROP EXTENSION IF EXISTS pgcrypto;
