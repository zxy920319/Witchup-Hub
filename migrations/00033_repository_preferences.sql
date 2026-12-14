-- +goose Up
ALTER TABLE project_repository_settings ADD COLUMN aliases text NOT NULL DEFAULT '',
 ADD COLUMN strategy text CHECK(strategy IN ('merge','squash','rebase'));
-- +goose Down
ALTER TABLE project_repository_settings ADD CONSTRAINT plain_preferences CHECK(aliases='' AND coalesce(strategy,'merge')='merge');
ALTER TABLE project_repository_settings DROP CONSTRAINT plain_preferences, DROP COLUMN aliases, DROP COLUMN strategy;
