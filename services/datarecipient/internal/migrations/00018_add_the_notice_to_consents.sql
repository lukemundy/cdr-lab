-- +goose Up
-- The notice of a bank at the CDR Arrangement Revocation endpoint
-- (services/datarecipient/design/arrangement-revocation.md and consent.md, DR-1243).
-- The arrangement ID stays after the deletion of the tokens, so that a notice finds its consent (DR-1230).
ALTER TABLE consents ADD COLUMN cdr_arrangement_id text, ADD COLUMN collection_ended_at timestamptz;

CREATE INDEX consents_arrangement ON consents (bank_brand_id, cdr_arrangement_id)
  WHERE cdr_arrangement_id IS NOT NULL;

-- The JWT IDs of the notices that the data recipient accepted. Each JWT ID has the data holder brand ID before it,
-- so that the same JWT ID from a different bank is a different value (DR-1224).
CREATE TABLE consumed_notice_jtis (
  jti text PRIMARY KEY,
  keep_until timestamptz NOT NULL
);

CREATE INDEX consumed_notice_jtis_keep_until_idx ON consumed_notice_jtis (keep_until);
