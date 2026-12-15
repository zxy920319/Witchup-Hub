-- +goose Up
ALTER TABLE group_decisions ADD COLUMN git jsonb CHECK (git IS NULL OR jsonb_typeof(git)='object');

-- +goose Down
-- Refuse to discard an immutable delivery on downgrade.
ALTER TABLE group_decisions ADD CONSTRAINT preserve_group_delivery CHECK (git IS NULL);
ALTER TABLE group_decisions DROP COLUMN git;
