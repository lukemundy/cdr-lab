-- +goose Up
-- The 90-day notifications (services/datarecipient/design/notifications.md, DR-1278 and DR-1279).
-- dashboard_uses has the last use of the dashboard by each member. It is a time of the member, not an event.
CREATE TABLE dashboard_uses (
  member_id bigint PRIMARY KEY,
  used_at timestamptz NOT NULL
);

-- ninety_day_from is the start of the 90-day clock from the events of the consent: the later of the agreement and the
-- last 90-day notification. It is null when the events end the consent.
ALTER TABLE consents ADD COLUMN ninety_day_from timestamptz;

CREATE INDEX consents_ninety_day ON consents (ninety_day_from) WHERE ninety_day_from IS NOT NULL;
