-- +goose Up
-- True when the stream of the consent needs a notification that it does not record
-- (services/datarecipient/design/notifications.md, DR-1287 and DR-1288).
ALTER TABLE consents ADD COLUMN notification_due boolean NOT NULL DEFAULT false;

CREATE INDEX consents_notification_due ON consents (consent_id) WHERE notification_due;
