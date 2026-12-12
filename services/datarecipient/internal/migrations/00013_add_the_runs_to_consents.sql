-- +goose Up
-- Each connection's last run, for the schedule and the web app's pages.
ALTER TABLE consents
  ADD COLUMN last_run_at timestamptz,
  ADD COLUMN last_run_failed boolean NOT NULL DEFAULT false,
  ADD COLUMN last_scheduled_at timestamptz;
