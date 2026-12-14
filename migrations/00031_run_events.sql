-- +goose Up
CREATE TABLE run_events(
 workspace_id uuid NOT NULL,project_id uuid NOT NULL,ticket_id uuid NOT NULL,version bigint NOT NULL,
 execution_id uuid NOT NULL,session_id uuid NOT NULL,kind text NOT NULL,
 reason text NOT NULL, previous_target text NOT NULL, target text,recipient uuid,
 acknowledged uuid, recorded_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(workspace_id,project_id,ticket_id,version),
 FOREIGN KEY(workspace_id,project_id,execution_id) REFERENCES executions,
 FOREIGN KEY(workspace_id,project_id,ticket_id,acknowledged) REFERENCES context_snapshots(workspace_id,project_id,ticket_id,id)
);
CREATE TRIGGER immutable_run_event BEFORE UPDATE OR DELETE ON run_events FOR EACH ROW EXECUTE FUNCTION protect_revision();
-- +goose Down
ALTER TABLE run_events ADD CONSTRAINT empty_events CHECK (false);
DROP TABLE run_events;
