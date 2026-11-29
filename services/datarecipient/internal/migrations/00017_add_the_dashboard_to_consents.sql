-- +goose Up
-- The details of each consent for the consumer dashboard (services/datarecipient/design/consumer-dashboard.md).
ALTER TABLE consents
  ADD COLUMN sharing_days integer NOT NULL DEFAULT 0,
  ADD COLUMN consent_version integer NOT NULL DEFAULT 0,
  ADD COLUMN not_authorised_at timestamptz,
  ADD COLUMN first_collected_at timestamptz,
  ADD COLUMN collection_count integer NOT NULL DEFAULT 0;

CREATE INDEX consents_of_member ON consents (member_id, given_at DESC);
