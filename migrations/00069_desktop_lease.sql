-- +goose Up
-- One owner-approved, single attempt per execution. No historical Agent or
-- Vault credential is a desktop credential. Keep verifier material out of audit.
CREATE TABLE desktop_delegations (
 workspace_id uuid NOT NULL, project_id uuid NOT NULL, execution_id uuid NOT NULL,
 owner_session uuid NOT NULL, verifier bytea NOT NULL UNIQUE CHECK(octet_length(verifier)=32),
 binding json NOT NULL CHECK(json_typeof(binding)='object'),
 delivery json NOT NULL DEFAULT '{}' CHECK(json_typeof(delivery)='object'),
 issued_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 expires_at timestamptz NOT NULL DEFAULT clock_timestamp()+interval '15 minutes',
 revoked_at timestamptz,
 PRIMARY KEY (workspace_id,project_id,execution_id),
 FOREIGN KEY (workspace_id,project_id,execution_id) REFERENCES executions,
 FOREIGN KEY (workspace_id,owner_session) REFERENCES owner_sessions
);
CREATE TABLE desktop_audit (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 workspace_id uuid NOT NULL, project_id uuid NOT NULL, execution_id uuid NOT NULL,
 action text NOT NULL, epoch bigint NOT NULL, sequence bigint NOT NULL,
 recorded_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 FOREIGN KEY (workspace_id,project_id,execution_id) REFERENCES desktop_delegations
);
-- +goose Down
DROP TABLE desktop_audit;
DROP TABLE desktop_delegations;
