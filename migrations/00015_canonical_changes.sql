-- +goose Up
CREATE TABLE canonical_changes (
 workspace_id uuid NOT NULL,
 project_id uuid NOT NULL,
 revision bigint NOT NULL,
 sha text NOT NULL CHECK (sha ~ '^[0-9a-f]{40}$'),
 pr bigint NOT NULL CHECK (pr>=0),
 rewritten boolean NOT NULL,
 detected_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(workspace_id,project_id,revision,sha),
 FOREIGN KEY(workspace_id,project_id,revision) REFERENCES repository_bindings
);
CREATE TABLE change_decisions (
 workspace_id uuid NOT NULL,
 project_id uuid NOT NULL,
 revision bigint NOT NULL,
 sha text NOT NULL,
 actor_id uuid NOT NULL,
 ticket_id uuid,
 reason text NOT NULL CHECK (btrim(reason)<>'' AND length(reason)<=2000),
 decided_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(workspace_id,project_id,revision,sha),
 FOREIGN KEY(workspace_id,project_id,revision,sha) REFERENCES canonical_changes,
 FOREIGN KEY(workspace_id,project_id,ticket_id) REFERENCES ticket_work,
 FOREIGN KEY(workspace_id,actor_id) REFERENCES actors(workspace_id,id)
);
CREATE TRIGGER immutable_change BEFORE UPDATE OR DELETE ON canonical_changes FOR EACH ROW EXECUTE FUNCTION protect_revision();
CREATE TRIGGER immutable_decision BEFORE UPDATE OR DELETE ON change_decisions FOR EACH ROW EXECUTE FUNCTION protect_revision();

-- +goose Down
DROP TABLE change_decisions;
DROP TABLE canonical_changes;
