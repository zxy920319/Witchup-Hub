-- +goose Up
-- Each bearer is a separate capability. Never union scopes across tokens.
CREATE TABLE agent_grants (
    workspace_id uuid NOT NULL,
    id uuid NOT NULL,
    project_id uuid NOT NULL,
    session_id uuid NOT NULL,
    verifier bytea NOT NULL UNIQUE CHECK (octet_length(verifier)=32),
    scopes text[] NOT NULL CHECK (
        array_ndims(scopes)=1 AND array_position(scopes,NULL) IS NULL
        AND scopes @> ARRAY['read']
        AND scopes <@ ARRAY['read','plan:write','claim','execution:start','execution:report',
            'execution:complete','project:create','instruction:publish','review:write']
    ),
    issued_by uuid NOT NULL,
    issued_at timestamptz NOT NULL DEFAULT statement_timestamp(),
    expires_at timestamptz NOT NULL CHECK (expires_at>issued_at),
    revoked_at timestamptz,
    PRIMARY KEY (workspace_id,id),
    FOREIGN KEY (workspace_id,issued_by) REFERENCES owner_sessions,
    FOREIGN KEY (workspace_id,project_id,session_id) REFERENCES collaboration_sessions
);

-- +goose StatementBegin
CREATE FUNCTION protect_agent_grant() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF OLD.revoked_at IS NOT NULL OR NEW.revoked_at IS NULL
       OR (to_jsonb(NEW) - 'revoked_at') IS DISTINCT FROM (to_jsonb(OLD) - 'revoked_at') THEN
        RAISE EXCEPTION 'only grant revocation is permitted' USING ERRCODE='23514';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER revoke_only BEFORE UPDATE ON agent_grants
    FOR EACH ROW EXECUTE FUNCTION protect_agent_grant();

CREATE TABLE agent_grant_audit (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    workspace_id uuid NOT NULL REFERENCES workspaces,
    grant_id uuid,
    device_id uuid,
    owner_session uuid,
    action text NOT NULL CHECK (action IN ('issue','revoke','authorize','revoke_device')),
    scope text NOT NULL,
    decision text NOT NULL,
    observed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    FOREIGN KEY (workspace_id,device_id) REFERENCES execution_devices,
    FOREIGN KEY (workspace_id,grant_id) REFERENCES agent_grants,
    FOREIGN KEY (workspace_id,owner_session) REFERENCES owner_sessions
);
CREATE TRIGGER immutable_grant_audit BEFORE UPDATE OR DELETE ON agent_grant_audit
    FOR EACH ROW EXECUTE FUNCTION protect_revision();

-- +goose Down
DROP TABLE agent_grant_audit, agent_grants;
DROP FUNCTION protect_agent_grant();
