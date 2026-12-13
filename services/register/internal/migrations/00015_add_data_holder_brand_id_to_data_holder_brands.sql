-- +goose Up
-- NULL for a brand that shares only product data, because its interim ID is not a dataHolderBrandId.
-- The migrate command then projects every stream again, so that existing rows get a value.
ALTER TABLE data_holder_brands ADD COLUMN data_holder_brand_id text;
