-- +goose Up
ALTER TABLE assistant_devices ADD COLUMN can_deliver boolean NOT NULL DEFAULT false, ADD COLUMN computer text NOT NULL DEFAULT '';
ALTER TABLE assistant_dispatches ADD COLUMN codex_thread uuid, ADD COLUMN delivery boolean NOT NULL DEFAULT false, ADD COLUMN question jsonb, ADD COLUMN reply text;
-- +goose Down
ALTER TABLE assistant_dispatches DROP COLUMN codex_thread, DROP COLUMN delivery, DROP COLUMN reply, DROP COLUMN question;
ALTER TABLE assistant_devices DROP COLUMN can_deliver, DROP COLUMN computer;
