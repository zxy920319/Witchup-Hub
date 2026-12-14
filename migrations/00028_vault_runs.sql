-- +goose Up
CREATE TABLE vault_runs(
 workspace_id uuid NOT NULL, id uuid NOT NULL, device uuid NOT NULL,
 project_id uuid NOT NULL, task uuid NOT NULL, actor uuid NOT NULL,
 file text NOT NULL, prompt text NOT NULL, state text NOT NULL DEFAULT 'queued',
 created timestamptz NOT NULL DEFAULT now(), expires timestamptz NOT NULL DEFAULT now()+interval '30 minutes',
 PRIMARY KEY(workspace_id,id),
 FOREIGN KEY(workspace_id,device) REFERENCES vault_pairs,
 FOREIGN KEY(workspace_id,project_id,task) REFERENCES ticket_work
);
CREATE UNIQUE INDEX vault_single_run ON vault_runs(workspace_id,device)
 WHERE state NOT IN ('finished','stopped','denied','failed','expired');
-- +goose Down
DROP TABLE vault_runs;
