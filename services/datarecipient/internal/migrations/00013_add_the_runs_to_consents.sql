-- +goose Up
-- The last run of each connection, for the schedule and the pages of the web app.
ALTER TABLE consents
  ADD COLUMN last_run_at timestamptz,
  ADD COLUMN last_run_failed boolean NOT NULL DEFAULT false,
  ADD COLUMN last_scheduled_at timestamptz;
