CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TYPE user_status AS ENUM('Active', 'Inactive', 'Blocked', 'Deleted');
CREATE TABLE users (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),

  name text NOT NULL,
  email text NOT NULL UNIQUE,
  password varchar(255),
  phone text NOT NULL UNIQUE,

  address text,
  status user_status NOT NULL DEFAULT 'Active',

  created_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Case-insensitive email uniqueness
CREATE UNIQUE INDEX users_email_unique_idx ON users (LOWER(email));

-- Unique phone
CREATE UNIQUE INDEX users_phone_unique_idx ON users (phone);

-- function to update updated_at
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = CURRENT_TIMESTAMP;
  RETURN NEW;
END;
$$ language 'plpgsql';

-- trigger
CREATE TRIGGER update_users_updated_at
BEFORE UPDATE ON users
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();