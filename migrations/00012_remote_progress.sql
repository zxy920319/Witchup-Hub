-- +goose Up
CREATE TABLE remote_progress (
    workspace_id uuid NOT NULL,
    project_id uuid NOT NULL,
    execution_id uuid NOT NULL,
    request_id uuid NOT NULL,
    summary text NOT NULL CHECK (summary ~ '[^[:space:]]' AND octet_length(summary)<=2048),
    recorded_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    PRIMARY KEY (workspace_id,project_id,execution_id,request_id),
    FOREIGN KEY (workspace_id,project_id,execution_id) REFERENCES executions
);
CREATE TRIGGER immutable_progress BEFORE UPDATE OR DELETE ON remote_progress
    FOR EACH ROW EXECUTE FUNCTION protect_revision();
-- +goose Down
DROP TABLE remote_progress;
