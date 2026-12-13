-- +goose Up
-- No backfill from local paths. Absence of a row means unbound.
CREATE TABLE repository_bindings (
    workspace_id uuid NOT NULL,
    project_id uuid NOT NULL,
    binding_id uuid NOT NULL,
    revision bigint NOT NULL CHECK (revision>0),
    github_id bigint NOT NULL CHECK (github_id>0),
    full_name text NOT NULL,
    canonical_branch text NOT NULL,
    merge_method text NOT NULL CHECK (merge_method IN ('merge','squash','rebase')),
    recorded_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    PRIMARY KEY (workspace_id,project_id,revision),
    FOREIGN KEY (workspace_id,project_id) REFERENCES projects(workspace_id,id)
);
CREATE TRIGGER immutable_binding BEFORE UPDATE OR DELETE ON repository_bindings
    FOR EACH ROW EXECUTE FUNCTION protect_revision();

-- +goose Down
DROP TABLE repository_bindings;
