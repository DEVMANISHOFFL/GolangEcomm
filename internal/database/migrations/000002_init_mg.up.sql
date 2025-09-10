CREATE TABLE users (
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
  two_fa_secret_encrypted text NULL,
  phone_number text NULL,
  phone_verified boolean NOT NULL DEFAULT false,
  locale text NULL,
  timezone text NULL,
  avatar_url text NULL,
  default_address_id uuid NULL,
  metadata jsonb NULL
);

-- Indexes & constraints
CREATE UNIQUE INDEX idx_users_email ON users ((lower(email)));
CREATE INDEX idx_users_role ON users(role);
