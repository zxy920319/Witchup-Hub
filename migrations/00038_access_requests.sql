-- +goose Up
CREATE TABLE access_requests (
 workspace_id uuid NOT NULL, project_id uuid NOT NULL, session_id uuid NOT NULL,
 id uuid PRIMARY KEY, source_grant uuid NOT NULL, device_id uuid NOT NULL,
 action text NOT NULL CHECK(action IN ('issue','revoke','revoke_device')),
 proposal jsonb NOT NULL, reason text NOT NULL,
 expires_at timestamptz NOT NULL DEFAULT clock_timestamp()+interval '10 minutes',
 decision text CHECK(decision IN ('approve','deny')), owner_session uuid, decided_at timestamptz,
 FOREIGN KEY(workspace_id,project_id,session_id) REFERENCES collaboration_sessions,
 FOREIGN KEY(workspace_id,source_grant) REFERENCES agent_grants,
 FOREIGN KEY(workspace_id,owner_session) REFERENCES owner_sessions,
 CHECK ((decision IS NULL)=(owner_session IS NULL) AND (decision IS NULL)=(decided_at IS NULL))
);
-- +goose Down
ALTER TABLE access_requests ADD CONSTRAINT empty_before_down CHECK(false);
DROP TABLE access_requests;
