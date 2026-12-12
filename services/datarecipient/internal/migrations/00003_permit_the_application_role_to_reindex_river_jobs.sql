-- +goose Up
-- The River reindexer runs REINDEX INDEX CONCURRENTLY on river_job's indexes, which needs MAINTAIN.
GRANT MAINTAIN ON river_job TO datarecipient_app;
