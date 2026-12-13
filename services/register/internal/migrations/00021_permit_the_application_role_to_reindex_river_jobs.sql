-- +goose Up
-- The River reindexer runs REINDEX INDEX CONCURRENTLY on the river_job indexes, which needs MAINTAIN.
GRANT MAINTAIN ON river_job TO register_app;
