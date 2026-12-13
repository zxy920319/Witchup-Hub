-- +goose Up
ALTER TABLE calendar_items ADD COLUMN archived boolean NOT NULL DEFAULT false;
-- +goose Down
ALTER TABLE calendar_items DROP COLUMN archived;
