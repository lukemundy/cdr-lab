-- +goose Up
-- The JWT ID store of the authorisation server library keeps each JWT ID until a time
-- (pkg/authserver/design/client-authentication.md, AUTH-0256).
DROP TABLE consumed_jtis;

CREATE TABLE consumed_jtis (
    jti text PRIMARY KEY,
    keep_until timestamptz NOT NULL
);

CREATE INDEX consumed_jtis_keep_until_idx ON consumed_jtis (keep_until);
