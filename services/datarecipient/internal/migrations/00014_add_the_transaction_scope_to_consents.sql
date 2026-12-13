-- +goose Up
-- True when the consent has bank:transactions:read, for an account's page.
ALTER TABLE consents ADD COLUMN transactions_shared boolean NOT NULL DEFAULT false;
