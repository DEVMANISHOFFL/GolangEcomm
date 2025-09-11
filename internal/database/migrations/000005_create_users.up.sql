-- enable pgcrypto for gen_random_uuid() and other helpers
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- users table (minimal production-ready fields)
CREATE TABLE IF NOT EXISTS users (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz NULL,
  email text NOT NULL,
  email_verified boolean NOT NULL DEFAULT false,
  email_verified_at timestamptz NULL,
  password_hash text NOT NULL,
  password_changed_at timestamptz NULL,
  failed_logins integer NOT NULL DEFAULT 0,
  locked_until timestamptz NULL,
  role text NOT NULL DEFAULT 'customer',
  is_active boolean NOT NULL DEFAULT true,
  last_login_at timestamptz NULL,
  two_fa_enabled boolean NOT NULL DEFAULT false,
  -- keep two_fa_secret encrypted or in a vault; placeholder column
  two_fa_secret_encrypted text NULL,
  phone_number text NULL,
  phone_verified boolean NOT NULL DEFAULT false,
  locale text NULL,
  timezone text NULL,
  avatar_url text NULL,
  default_address_id uuid NULL,
  metadata jsonb NULL
);

-- case-insensitive unique email
CREATE UNIQUE INDEX IF NOT EXISTS ux_users_email_lower ON users (lower(email));

-- useful index on role + active (fast queries for admin lists)
CREATE INDEX IF NOT EXISTS idx_users_role_active ON users (role, is_active);

-- trigger function to auto-update `updated_at`
CREATE OR REPLACE FUNCTION trg_set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS set_updated_at ON users;
CREATE TRIGGER set_updated_at
BEFORE UPDATE ON users
FOR EACH ROW
EXECUTE FUNCTION trg_set_updated_at();


-- refresh_tokens table: store only token_hash (never raw token), device info, expiry, revoked
CREATE TABLE IF NOT EXISTS refresh_tokens (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash text NOT NULL,         -- store hash (HMAC-SHA256/sha256) of the token
  user_agent text NULL,
  ip inet NULL,
  device_id text NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  expires_at timestamptz NOT NULL,
  revoked boolean NOT NULL DEFAULT false
);

-- indexes for lookups and cleanup
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user ON refresh_tokens(user_id);
CREATE UNIQUE INDEX IF NOT EXISTS ux_refresh_tokens_hash ON refresh_tokens(token_hash);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_expires_at ON refresh_tokens(expires_at);

ALTER TABLE refresh_tokens ADD COLUMN device_id text;
