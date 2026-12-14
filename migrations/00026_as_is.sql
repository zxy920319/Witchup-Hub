-- +goose Up
CREATE TABLE partial_checks (
 workspace_id uuid NOT NULL,project_id uuid NOT NULL,execution_id uuid NOT NULL,request_id uuid NOT NULL,
 criterion text NOT NULL,evidence text NOT NULL,at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(workspace_id,project_id,execution_id,request_id,criterion),
 FOREIGN KEY(workspace_id,project_id,execution_id) REFERENCES executions
);
CREATE TABLE owner_stops (
 workspace_id uuid NOT NULL,project_id uuid NOT NULL,ticket_id uuid NOT NULL,version bigint NOT NULL,
 actor_id uuid NOT NULL,note text NOT NULL,criteria jsonb NOT NULL,at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(workspace_id,project_id,ticket_id,version),
 FOREIGN KEY(workspace_id,project_id,ticket_id) REFERENCES ticket_work,
 FOREIGN KEY(workspace_id,actor_id) REFERENCES actors(workspace_id,id)
);
CREATE TRIGGER immutable_stop BEFORE UPDATE OR DELETE ON owner_stops FOR EACH ROW EXECUTE FUNCTION protect_revision();
CREATE TRIGGER immutable_check BEFORE UPDATE OR DELETE ON partial_checks FOR EACH ROW EXECUTE FUNCTION protect_revision();
-- +goose Down
DROP TABLE owner_stops;
DROP TABLE partial_checks;
