-- +goose Up
CREATE TABLE execution_devices (
    workspace_id uuid NOT NULL REFERENCES workspaces,
    id uuid NOT NULL,
    label text NOT NULL CHECK (label ~ '[^[:space:]]'),
    public_id uuid NOT NULL UNIQUE,
    last_seen_at timestamptz,
    revoked_at timestamptz,
    PRIMARY KEY (workspace_id,id)
);

-- A provider identifies an adapter, not a principal. Each profile has its
-- own agent actor so existing project grants cannot bleed across devices.
ALTER TABLE actors ADD CONSTRAINT actor_role_binding UNIQUE (workspace_id,id,role);
CREATE TABLE agent_instances (
    workspace_id uuid NOT NULL,
    device_id uuid NOT NULL,
    id uuid NOT NULL,
    actor_id uuid NOT NULL,
    actor_role text NOT NULL DEFAULT 'agent' CHECK (actor_role='agent'),
    provider text NOT NULL CHECK (provider ~ '^[a-z][a-z0-9_-]{0,62}$'),
    profile_label text NOT NULL CHECK (profile_label ~ '[^[:space:]]'),
    PRIMARY KEY (workspace_id,device_id,id),
    UNIQUE (workspace_id,actor_id),
    UNIQUE (workspace_id,device_id,id,actor_id),
    FOREIGN KEY (workspace_id,device_id) REFERENCES execution_devices,
    FOREIGN KEY (workspace_id,actor_id,actor_role) REFERENCES actors(workspace_id,id,role)
);

CREATE TABLE workspace_bindings (
    workspace_id uuid NOT NULL,
    project_id uuid NOT NULL,
    device_id uuid NOT NULL,
    id uuid NOT NULL,
    local_path text NOT NULL CHECK (local_path ~ '[^[:space:]]'),
    branch text NOT NULL CHECK (branch ~ '[^[:space:]]'),
    worktree boolean NOT NULL,
    PRIMARY KEY (workspace_id,project_id,device_id,id),
    FOREIGN KEY (workspace_id,project_id) REFERENCES projects(workspace_id,id),
    FOREIGN KEY (workspace_id,device_id) REFERENCES execution_devices
);

CREATE TRIGGER immutable_agent_instance BEFORE UPDATE OR DELETE ON agent_instances
    FOR EACH ROW EXECUTE FUNCTION protect_revision();
CREATE TRIGGER immutable_workspace_binding BEFORE UPDATE OR DELETE ON workspace_bindings
    FOR EACH ROW EXECUTE FUNCTION protect_revision();

-- Legacy sessions remain readable and endable. Never invent device bindings
-- for existing rows or let a new registration retroactively authorize one.
ALTER TABLE collaboration_sessions ADD COLUMN binding_id uuid;
ALTER TABLE collaboration_sessions ADD CONSTRAINT session_checkout
    FOREIGN KEY (workspace_id,project_id,device_id,binding_id) REFERENCES workspace_bindings;
ALTER TABLE collaboration_sessions ADD CONSTRAINT session_instance
    FOREIGN KEY (workspace_id,device_id,profile_id,actor_id)
    REFERENCES agent_instances(workspace_id,device_id,id,actor_id) NOT VALID;

-- +goose StatementBegin
CREATE FUNCTION protect_session_checkout() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP='INSERT' AND NEW.binding_id IS NULL THEN
        RAISE EXCEPTION 'workspace binding required' USING ERRCODE='23514';
    ELSIF TG_OP='UPDATE' AND NEW.binding_id IS DISTINCT FROM OLD.binding_id THEN
        RAISE EXCEPTION 'workspace binding is immutable' USING ERRCODE='23514';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER bound_checkout BEFORE INSERT OR UPDATE OF binding_id ON collaboration_sessions
    FOR EACH ROW EXECUTE FUNCTION protect_session_checkout();

CREATE VIEW live_device_sessions AS
SELECT s.workspace_id,s.project_id,s.id,s.actor_id,s.device_id,s.profile_id,s.binding_id,s.native_id
FROM collaboration_sessions s
JOIN actors a ON a.workspace_id=s.workspace_id AND a.id=s.actor_id
JOIN execution_devices d ON d.workspace_id=s.workspace_id AND d.id=s.device_id
WHERE s.ended_at IS NULL AND s.binding_id IS NOT NULL AND NOT a.disabled
  AND a.role='agent' AND d.revoked_at IS NULL;

-- +goose Down
DROP VIEW live_device_sessions;
DROP TRIGGER bound_checkout ON collaboration_sessions;
DROP FUNCTION protect_session_checkout();
ALTER TABLE collaboration_sessions DROP CONSTRAINT session_instance, DROP COLUMN binding_id;
DROP TABLE workspace_bindings, agent_instances, execution_devices;
ALTER TABLE actors DROP CONSTRAINT actor_role_binding;
