-- +goose Up
-- One registration of the software product at each bank, keyed by the bank's brand ID on the Register.
CREATE TABLE registrations (
  bank_brand_id text PRIMARY KEY,
  client_id text NOT NULL,
  registered_at timestamptz NOT NULL DEFAULT now()
);
