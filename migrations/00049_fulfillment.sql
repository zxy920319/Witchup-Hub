-- +goose Up
CREATE TABLE fulfillment_events (
 workspace_id uuid NOT NULL, project_id uuid NOT NULL, revision bigint NOT NULL,
 actor_id uuid NOT NULL, session_id uuid, recorded_at timestamptz NOT NULL,
 change jsonb NOT NULL,
 PRIMARY KEY (workspace_id,project_id,revision),
 FOREIGN KEY (workspace_id,project_id) REFERENCES projects(workspace_id,id)
);
-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN
 IF EXISTS (SELECT FROM fulfillment_events) THEN RAISE EXCEPTION 'Delivery history would be lost'; END IF;
END $$;
-- +goose StatementEnd
DROP TABLE fulfillment_events;
