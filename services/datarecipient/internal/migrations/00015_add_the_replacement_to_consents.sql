-- +goose Up
-- The consent that a new connection replaces, and the time of the replacement
-- (services/datarecipient/design/authorisation.md, DR-0920 and DR-0921).
ALTER TABLE consents ADD COLUMN replaces_consent_id uuid, ADD COLUMN replaced_at timestamptz;

CREATE INDEX consents_replaces ON consents (replaces_consent_id) WHERE replaces_consent_id IS NOT NULL;
