-- +goose Up
CREATE TABLE group_decisions (
 workspace_id uuid NOT NULL, project_id uuid NOT NULL,ticket_id uuid NOT NULL,
 id uuid NOT NULL DEFAULT gen_random_uuid(), session_id uuid NOT NULL,
 summary text NOT NULL, evidence jsonb NOT NULL, children jsonb NOT NULL, version bigint NOT NULL,
 recorded_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(workspace_id,project_id,ticket_id,version),
 FOREIGN KEY(workspace_id,project_id,ticket_id) REFERENCES ticket_work,
 FOREIGN KEY(workspace_id,project_id,session_id) REFERENCES collaboration_sessions
);
CREATE TRIGGER immutable_group_decision BEFORE UPDATE OR DELETE ON group_decisions FOR EACH ROW EXECUTE FUNCTION protect_revision();
CREATE TABLE manual_reviews (
 workspace_id uuid NOT NULL,project_id uuid NOT NULL,ticket_id uuid NOT NULL,
 actor_id uuid NOT NULL, recorded_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(workspace_id,project_id,ticket_id),
 FOREIGN KEY(workspace_id,project_id,ticket_id) REFERENCES ticket_work,
 FOREIGN KEY(workspace_id,actor_id) REFERENCES actors(workspace_id,id)
);
-- +goose Down
DROP TABLE manual_reviews;
DROP TABLE group_decisions;
