-- +goose Up
-- Members and pending sign-ups are rows that the data recipient changes and deletes, with no events
-- (services/datarecipient/design/sign-up.md). email_key is the address in lower case: one member for each address.
CREATE TABLE members (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  email text NOT NULL,
  email_key text NOT NULL UNIQUE,
  password_hash text NOT NULL,
  created_at timestamptz NOT NULL
);

-- A pending sign-up has no password. The data recipient keeps only the SHA-256 hash of the token of its link.
CREATE TABLE pending_sign_ups (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  email text NOT NULL,
  email_key text NOT NULL,
  token_hash bytea NOT NULL UNIQUE CHECK (length(token_hash) = 32),
  expires_at timestamptz NOT NULL
);

CREATE INDEX pending_sign_ups_email_key ON pending_sign_ups (email_key);
CREATE INDEX pending_sign_ups_expires_at ON pending_sign_ups (expires_at);
