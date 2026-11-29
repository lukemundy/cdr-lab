-- +goose Up
-- True when the consent has bank:transactions:read, for the page of an account.
ALTER TABLE consents ADD COLUMN transactions_shared boolean NOT NULL DEFAULT false;
