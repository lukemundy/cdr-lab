-- +goose Up
-- A member has at most one reset link: a new request replaces the row, so the earlier link stops working
-- (services/datarecipient/design/sign-in.md). The data recipient stores only the SHA-256 hash of the token.
CREATE TABLE password_resets (
  member_id bigint PRIMARY KEY REFERENCES members (id) ON DELETE CASCADE,
  token_hash bytea NOT NULL UNIQUE CHECK (length(token_hash) = 32),
  expires_at timestamptz NOT NULL
);

CREATE INDEX password_resets_expires_at ON password_resets (expires_at);
