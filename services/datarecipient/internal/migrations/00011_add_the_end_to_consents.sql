-- +goose Up
-- The end of a consent at the end of its sharing period, and the deletion of its data and tokens.
ALTER TABLE consents ADD COLUMN expired_at timestamptz, ADD COLUMN data_deleted_at timestamptz;

CREATE INDEX consents_to_end ON consents (expires_at) WHERE data_deleted_at IS NULL;

CREATE INDEX authorisation_flows_open ON authorisation_flows (started_at) WHERE ended_at IS NULL;
