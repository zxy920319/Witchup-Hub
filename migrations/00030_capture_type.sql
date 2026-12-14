-- +goose Up
ALTER TABLE owner_captures ADD COLUMN task_type text NOT NULL DEFAULT 'general' CHECK (task_type IN ('general','code'));
-- +goose Down
ALTER TABLE owner_captures ADD CONSTRAINT no_code_before_downgrade CHECK(task_type='general');
ALTER TABLE owner_captures DROP CONSTRAINT no_code_before_downgrade, DROP COLUMN task_type;
