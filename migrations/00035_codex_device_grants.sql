-- +goose Up
-- Existing credentials always retain their original session boundary.
ALTER TABLE agent_grants ADD COLUMN codex_device boolean NOT NULL DEFAULT false;
ALTER TABLE agent_grant_audit ADD COLUMN resolved_session_id uuid;
-- +goose Down
-- An older server cannot represent a device-wide grant.
ALTER TABLE agent_grants ADD CONSTRAINT revoke_shared_before_down CHECK (NOT codex_device OR revoked_at IS NOT NULL);
ALTER TABLE agent_grants DROP CONSTRAINT revoke_shared_before_down, DROP COLUMN codex_device;
ALTER TABLE agent_grant_audit DROP COLUMN resolved_session_id;
