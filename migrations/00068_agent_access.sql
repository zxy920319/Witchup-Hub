-- +goose Up
-- Group management only. Never redirect credential checks or session ownership.
ALTER TABLE execution_devices ADD COLUMN managed_by uuid,
 ADD FOREIGN KEY(workspace_id,managed_by) REFERENCES execution_devices,
 ADD CHECK(managed_by IS DISTINCT FROM id);

CREATE TABLE agent_access_events (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 workspace_id uuid NOT NULL, device uuid NOT NULL, owner_session uuid NOT NULL,
 changed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 change jsonb NOT NULL,
 FOREIGN KEY(workspace_id,device) REFERENCES execution_devices,
 FOREIGN KEY(workspace_id,owner_session) REFERENCES owner_sessions
);
CREATE TRIGGER immutable_access_event BEFORE UPDATE OR DELETE ON agent_access_events
 FOR EACH ROW EXECUTE FUNCTION protect_revision();

CREATE TABLE agent_access_pending (
 workspace_id uuid NOT NULL, device uuid NOT NULL, project_id uuid NOT NULL,
 anchor uuid NOT NULL, owner_session uuid NOT NULL, selection jsonb NOT NULL,
 expires timestamptz NOT NULL DEFAULT clock_timestamp()+interval '24 hours',
 PRIMARY KEY(workspace_id,device,project_id),
 FOREIGN KEY(workspace_id,device) REFERENCES device_consents(workspace_id,device),
 FOREIGN KEY(workspace_id,project_id) REFERENCES projects(workspace_id,id),
 FOREIGN KEY(workspace_id,anchor) REFERENCES agent_grants,
 FOREIGN KEY(workspace_id,owner_session) REFERENCES owner_sessions
);

-- Only an owner edit recorded in this transaction can change a live grant.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION protect_agent_grant() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF OLD.revoked_at IS NULL AND NEW.revoked_at IS NOT NULL AND
    (to_jsonb(NEW)-'revoked_at')=(to_jsonb(OLD)-'revoked_at') THEN RETURN NEW; END IF;
 IF OLD.revoked_at IS NULL AND OLD.expires_at>clock_timestamp() AND
    (to_jsonb(NEW)-'scopes'-'expires_at')=(to_jsonb(OLD)-'scopes'-'expires_at')
    AND EXISTS (SELECT 1 FROM agent_access_events e WHERE e.workspace_id=OLD.workspace_id
      AND e.xmin=pg_current_xact_id()::text::xid AND e.change->>'Grant'=OLD.id::text
      AND e.change->'Scopes'=to_jsonb(NEW.scopes) AND (e.change->>'Expires')::timestamptz=NEW.expires_at)
 THEN RETURN NEW; END IF;
 RAISE EXCEPTION 'invalid grant update' USING ERRCODE='23514';
END;
$$;
-- +goose StatementEnd

-- +goose Down
ALTER TABLE agent_access_pending ADD CONSTRAINT empty_pending CHECK(false);
ALTER TABLE agent_access_events ADD CONSTRAINT preserve_changes CHECK(false);
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION protect_agent_grant() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF OLD.revoked_at IS NOT NULL OR NEW.revoked_at IS NULL OR
    (to_jsonb(NEW)-'revoked_at') IS DISTINCT FROM (to_jsonb(OLD)-'revoked_at') THEN
    RAISE EXCEPTION 'only grant revocation is permitted' USING ERRCODE='23514';
 END IF;
 RETURN NEW;
END;
$$;
-- +goose StatementEnd
DROP TABLE agent_access_pending,agent_access_events;
ALTER TABLE execution_devices DROP COLUMN managed_by;
