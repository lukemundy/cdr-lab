-- +goose Up
-- The read model of the consent streams. A consent with an authorisation is a connection.
CREATE TABLE consents (
  consent_id uuid PRIMARY KEY,
  member_id bigint NOT NULL,
  bank_brand_id text NOT NULL,
  given_at timestamptz NOT NULL,
  authorised_at timestamptz,
  expires_at timestamptz,
  -- The error code of a flow with no authorisation.
  failure text
);

CREATE INDEX consents_member_id ON consents (member_id, authorised_at DESC);

-- One authorisation flow for each consent. The columns of the record of the flow stay after the flow ends, and the
-- columns of the secrets of the flow are null after it ends.
CREATE TABLE authorisation_flows (
  consent_id uuid PRIMARY KEY,
  member_id bigint NOT NULL,
  client_ip text NOT NULL,
  scopes text[] NOT NULL,
  sharing_days integer NOT NULL,
  started_at timestamptz NOT NULL,
  -- The SHA-256 of the session ID and of the state, so that a copy of the table cannot complete a flow.
  session_hash bytea,
  state_hash bytea UNIQUE,
  nonce text,
  code_verifier text,
  issuer text,
  client_id text,
  ended_at timestamptz
);

-- The tokens of each connection, which the data recipient deletes at the end of the consent.
CREATE TABLE connection_tokens (
  consent_id uuid PRIMARY KEY,
  cdr_arrangement_id text NOT NULL,
  access_token text NOT NULL,
  access_token_expires_at timestamptz NOT NULL,
  refresh_token text NOT NULL,
  refresh_token_expires_at timestamptz NOT NULL
);
