-- +goose Up
-- Run once with writers stopped. Snapshot the effective board as of v49.
CREATE TABLE parent_backfills (
    workspace_id uuid NOT NULL, project_id uuid NOT NULL, ticket_id uuid NOT NULL,
    version bigint NOT NULL, previous_state text NOT NULL,
    descendant_id uuid NOT NULL, source text NOT NULL, reason text NOT NULL,
    recorded_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (workspace_id, project_id, ticket_id),
    FOREIGN KEY (workspace_id, project_id) REFERENCES projects(workspace_id,id)
);
CREATE TRIGGER immutable_parent_backfill BEFORE UPDATE OR DELETE ON parent_backfills
    FOR EACH ROW EXECUTE FUNCTION protect_revision();

-- Mirror BoardEdits: context reads are not edits. Use only receipted writes
-- and accepted transfers, with the highest task version winning.
WITH RECURSIVE revisions AS (
    SELECT s.workspace_id, s.project_id, s.ticket_id, s.canonical_json::json->'ticket' AS ticket
    FROM command_receipts cr JOIN context_snapshots s
      ON (s.workspace_id,s.project_id,s.id::text)=(cr.workspace_id,cr.project_id,cr.etag)
    JOIN actors a ON a.workspace_id=cr.workspace_id AND a.id=cr.actor_id
    WHERE (a.role='owner' AND cr.session_id IS NULL AND cr.operation='POST /app/board/edit/'||s.ticket_id::text)
       OR (cr.session_id IS NOT NULL AND cr.operation='POST /remote/v1/manage/task/'||s.ticket_id::text)
    UNION ALL
    SELECT workspace_id, destination, ticket_id, ticket FROM ticket_transfers
), edits AS (
    SELECT DISTINCT ON (workspace_id,project_id,ticket_id) * FROM revisions
    ORDER BY workspace_id,project_id,ticket_id,(ticket->>'task_version')::bigint DESC
), cards AS (
    SELECT w.workspace_id, w.project_id, w.id, w.state, w.row_version,
        CASE WHEN e.ticket->'board_parent' IS NOT NULL THEN (e.ticket->>'board_parent')::uuid
             ELSE l.parent_ticket_id END AS parent,
        CASE WHEN (e.ticket->>'board_row_version')::bigint=w.row_version
             THEN coalesce((e.ticket->>'board_state_version')::bigint,w.row_version)
             ELSE w.row_version END AS state_version
    FROM ticket_work w
    JOIN projects p ON p.workspace_id=w.workspace_id AND p.id=w.project_id
    LEFT JOIN edits e ON (e.workspace_id,e.project_id,e.ticket_id)=(w.workspace_id,w.project_id,w.id)
    LEFT JOIN legacy_ticket_links l ON (l.workspace_id,l.project_id,l.ticket_id)=(w.workspace_id,w.project_id,w.id)
    LEFT JOIN legacy_records r ON r.workspace_id=w.workspace_id AND r.collection='tickets' AND r.source_id=w.id::text
    WHERE NOT p.archived AND w.state NOT IN ('cancelled','done')
      AND NOT coalesce((e.ticket->>'board_archive')::boolean,false)
      AND NOT coalesce((r.record->>'archived')::boolean,false)
), chain(workspace_id,project_id,id,descendant) AS (
    SELECT workspace_id,project_id,parent,id FROM cards WHERE state='in_progress' AND parent IS NOT NULL
    UNION
    SELECT a.workspace_id,a.project_id,c.parent,a.descendant FROM chain a
    JOIN cards c USING (workspace_id,project_id,id) WHERE c.parent IS NOT NULL
), targets AS (
    -- One deterministic example per parent, even for overlapping active paths.
    SELECT DISTINCT ON (c.workspace_id,c.project_id,c.id) c.*, a.descendant
    FROM chain a JOIN cards c USING (workspace_id,project_id,id)
    WHERE c.state IN ('todo','backlog') AND NOT EXISTS (
        SELECT FROM owner_board_moves m
        WHERE (m.workspace_id,m.project_id,m.ticket_id,m.version,m.state)
            =(c.workspace_id,c.project_id,c.id,c.state_version,c.state))
    ORDER BY c.workspace_id,c.project_id,c.id,a.descendant
), changed AS (
    UPDATE ticket_work w SET state='in_progress', row_version=w.row_version+1
    FROM targets t WHERE (w.workspace_id,w.project_id,w.id,w.row_version)
                       =(t.workspace_id,t.project_id,t.id,t.row_version)
    RETURNING w.workspace_id,w.project_id,w.id,w.row_version,t.state,t.descendant
)
INSERT INTO parent_backfills(workspace_id,project_id,ticket_id,version,previous_state,descendant_id,source,reason)
SELECT *, 'migration-00050', 'Parent advanced because a descendant was already in progress' FROM changed;

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN
 IF EXISTS (SELECT FROM parent_backfills) THEN RAISE EXCEPTION 'Parent backfill history would be lost'; END IF;
END $$;
-- +goose StatementEnd
DROP TABLE parent_backfills;
