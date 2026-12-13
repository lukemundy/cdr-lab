-- +goose Up
-- The Register adds a key set's row at its next start, even for a key set that exists before this migration.
CREATE TABLE key_sets (
    key_set text PRIMARY KEY,
    version bigint NOT NULL
);
