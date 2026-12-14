-- +goose Up
ALTER TABLE vault_runs ADD COLUMN agent_session uuid,
 ADD FOREIGN KEY (workspace_id,project_id,agent_session) REFERENCES collaboration_sessions(workspace_id,project_id,id);
CREATE TABLE vault_proposals(
 workspace_id uuid NOT NULL, project_id uuid NOT NULL, session_id uuid NOT NULL,
 id uuid NOT NULL, device uuid NOT NULL, expires timestamptz NOT NULL DEFAULT now()+interval '5 minutes',
 state text NOT NULL DEFAULT 'pending' CHECK(state IN ('pending','approved','denied')),
 PRIMARY KEY(workspace_id,id),
 FOREIGN KEY(workspace_id,project_id,session_id) REFERENCES collaboration_sessions(workspace_id,project_id,id)
);
-- +goose Down
ALTER TABLE vault_runs ADD CONSTRAINT preserve_agent_history CHECK(agent_session IS NULL);
ALTER TABLE vault_runs DROP COLUMN agent_session;
DROP TABLE vault_proposals;
