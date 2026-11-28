-- +goose Up
-- The member details are a row that the member corrects and that the data recipient deletes with the member, with no
-- events (services/datarecipient/design/sign-up.md). An empty family name is the family name of a member with one
-- name. The mobile number is in the E.164 form.
CREATE TABLE member_details (
  member_id bigint PRIMARY KEY REFERENCES members (id) ON DELETE CASCADE,
  given_names text NOT NULL,
  family_name text NOT NULL,
  date_of_birth date NOT NULL,
  mobile_number text NOT NULL,
  unit text NOT NULL,
  street_number text NOT NULL,
  street_name text NOT NULL,
  suburb text NOT NULL,
  state text NOT NULL,
  postcode text NOT NULL,
  updated_at timestamptz NOT NULL
);
