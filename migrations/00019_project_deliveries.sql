-- +goose Up
CREATE TABLE project_deliveries (
 workspace_id uuid NOT NULL, project_id uuid NOT NULL, id uuid NOT NULL,
 github_id bigint NOT NULL CHECK(github_id>0), pr bigint NOT NULL CHECK(pr>0),
 binding_revision bigint NOT NULL, source_url text NOT NULL,
 status text NOT NULL CHECK(status IN ('pending','open','closed','merged')),
 merged_at timestamptz, sha text, observed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 provider_updated timestamptz, data jsonb NOT NULL,
 PRIMARY KEY(workspace_id,project_id,id),
 UNIQUE(workspace_id,project_id,github_id,pr),
 FOREIGN KEY(workspace_id,project_id,binding_revision) REFERENCES repository_bindings,
 CHECK ((status='merged' AND merged_at IS NOT NULL AND sha IS NOT NULL AND sha ~ '^[0-9a-f]{40}$')
 OR (status<>'merged' AND merged_at IS NULL AND sha IS NULL))
);
CREATE TABLE delivery_history (
 workspace_id uuid NOT NULL, project_id uuid NOT NULL, id uuid NOT NULL,
 request_id uuid NOT NULL, actor uuid NOT NULL, source text NOT NULL, body jsonb NOT NULL,
 recorded_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(workspace_id,project_id,request_id),
 FOREIGN KEY(workspace_id,project_id,id) REFERENCES project_deliveries
);
CREATE TRIGGER immutable_delivery_history BEFORE UPDATE OR DELETE ON delivery_history FOR EACH ROW EXECUTE FUNCTION protect_revision();
CREATE INDEX delivery_versions ON delivery_history(workspace_id,project_id,id,recorded_at);
-- +goose Down
DROP TABLE delivery_history;
DROP TABLE project_deliveries;
