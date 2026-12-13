-- +goose Up
CREATE TABLE evidence_ledger (
 workspace_id uuid NOT NULL,
 project_id uuid NOT NULL,
 ticket_id uuid NOT NULL,
 snapshot_id uuid NOT NULL,
 evidence_id text NOT NULL CHECK (btrim(evidence_id)<>''),
 dimension text NOT NULL CHECK (dimension IN ('context_acknowledged','integration','checks','acceptance','deployment','runtime')),
 source_kind text NOT NULL CHECK (source_kind IN ('agent_report','local_test_report','owner_confirmation','provider_verified','runtime_observation')),
 source_identity text NOT NULL CHECK (btrim(source_identity)<>''),
 external_id text NOT NULL,
 observed_at timestamptz NOT NULL,
 recorded_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 digest text NOT NULL CHECK (digest ~ '^[0-9a-f]{64}$'),
 outcome text NOT NULL CHECK (outcome IN ('pass','fail','unknown')),
 payload jsonb NOT NULL,
 PRIMARY KEY (workspace_id,project_id,evidence_id),
 FOREIGN KEY (workspace_id,project_id,ticket_id,snapshot_id) REFERENCES context_snapshots(workspace_id,project_id,ticket_id,id),
 CHECK ((source_kind='provider_verified')=(external_id<>''))
);
CREATE INDEX evidence_ticket ON evidence_ledger(workspace_id,project_id,ticket_id,recorded_at);
CREATE TRIGGER immutable_evidence BEFORE UPDATE OR DELETE ON evidence_ledger
 FOR EACH ROW EXECUTE FUNCTION protect_revision();

-- +goose Down
DROP TABLE evidence_ledger;
