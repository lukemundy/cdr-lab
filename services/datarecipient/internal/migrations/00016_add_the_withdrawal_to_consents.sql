-- +goose Up
-- The withdrawal of a consent and its method. A replacement is a withdrawal
-- (services/datarecipient/design/consent.md, DR-1196, and authorisation.md, DR-0920).
ALTER TABLE consents RENAME COLUMN replaced_at TO withdrawn_at;
ALTER TABLE consents ADD COLUMN withdrawal_method text;

CREATE INDEX consents_withdrawn ON consents (withdrawn_at) WHERE withdrawn_at IS NOT NULL AND data_deleted_at IS NULL;
