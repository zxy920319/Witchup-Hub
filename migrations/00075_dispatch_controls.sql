-- +goose Up
ALTER TABLE assistant_dispatches
 ADD COLUMN control text NOT NULL DEFAULT '',
 ADD COLUMN note text NOT NULL DEFAULT '',
 ADD COLUMN result jsonb,
 ADD COLUMN events jsonb NOT NULL DEFAULT '[]';
-- +goose Down
ALTER TABLE assistant_dispatches DROP COLUMN control, DROP COLUMN note, DROP COLUMN result, DROP COLUMN events;
