-- +goose Up
CREATE TABLE assistant_reviews(
 workspace_id uuid NOT NULL,project_id uuid NOT NULL,device_id uuid NOT NULL,
 ticket_id uuid NOT NULL,review_id uuid PRIMARY KEY,lease_id uuid NOT NULL,
 snapshot_id uuid NOT NULL,model text NOT NULL,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),taken_at timestamptz,
 report jsonb, completed_at timestamptz, cancelled boolean NOT NULL DEFAULT false,
 FOREIGN KEY(workspace_id,project_id,device_id) REFERENCES assistant_devices,
 FOREIGN KEY(workspace_id,project_id,ticket_id) REFERENCES ticket_work(workspace_id,project_id,id) ON DELETE CASCADE
);
CREATE UNIQUE INDEX one_active_review ON assistant_reviews(workspace_id,project_id,ticket_id,snapshot_id)
 WHERE NOT cancelled AND report IS NULL;
-- +goose Down
DROP TABLE assistant_reviews;
