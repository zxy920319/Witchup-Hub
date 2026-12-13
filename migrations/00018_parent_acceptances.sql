-- +goose Up
-- Operator reconciliation is distinct from a new owner login or agent result.
CREATE TABLE imported_parent_acceptances (
    workspace_id uuid NOT NULL,
    project_id uuid NOT NULL,
    id uuid NOT NULL,
    ticket_id uuid NOT NULL,
    snapshot_id uuid NOT NULL,
    previous_version bigint NOT NULL CHECK(previous_version > 0),
    -- The operator records a historical decision, not a live owner session.
    actor_id uuid CHECK(actor_id IS NULL),
    decision jsonb NOT NULL CHECK(jsonb_typeof(decision)='object'),
    recorded_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    PRIMARY KEY (workspace_id,project_id,id),
    UNIQUE (workspace_id,project_id,ticket_id,previous_version),
    FOREIGN KEY (workspace_id,project_id,ticket_id) REFERENCES ticket_work,
    FOREIGN KEY (workspace_id,project_id,ticket_id,snapshot_id) REFERENCES context_snapshots(workspace_id,project_id,ticket_id,id)
);
CREATE TRIGGER preserve_parent_acceptance BEFORE UPDATE OR DELETE ON imported_parent_acceptances
    FOR EACH ROW EXECUTE FUNCTION protect_revision();
CREATE TRIGGER parent_acceptance_event AFTER INSERT ON imported_parent_acceptances
    FOR EACH ROW EXECUTE FUNCTION record_work_event('parent.owner_acceptance_reconciled');

-- +goose Down
ALTER TABLE imported_parent_acceptances ADD CONSTRAINT empty_before_downgrade CHECK(false);
DROP TABLE imported_parent_acceptances;
