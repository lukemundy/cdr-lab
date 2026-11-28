-- +goose Up
-- One registration of the software product at each bank, by the brand ID of the bank on the Register.
CREATE TABLE registrations (
  bank_brand_id text PRIMARY KEY,
  client_id text NOT NULL,
  registered_at timestamptz NOT NULL DEFAULT now()
);
