-- +goose Up
-- SSA JWT IDs are separate from other JWT IDs, because a different issuer issues them. Each stays until
-- its SSA expires.
CREATE TABLE consumed_ssa_jtis (
    jti text PRIMARY KEY,
    expires_at timestamptz NOT NULL
);

CREATE INDEX consumed_ssa_jtis_expires_at_idx ON consumed_ssa_jtis (expires_at);
