package postgres

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"strings"
)

func (q *Queries) CloseGroups(ctx context.Context, a RemoteContextParams, expected RemoteContextRow, sid uuid.UUID, summary string, evidence map[string]string) error {
	if strings.TrimSpace(summary) == "" {
		return ErrInvalidCommand
	}
	if evidence == nil {
		evidence = map[string]string{}
	}
	// Serialize membership changes before locking the parent and its children.
	var project uuid.UUID
	if err := q.db.QueryRow(ctx, "SELECT id FROM projects WHERE workspace_id=$1 AND id=$2 AND NOT archived FOR UPDATE", a.WorkspaceID, a.ProjectID).Scan(&project); err != nil {
		return err
	}
	var version int64
	var raw []byte
	err := q.db.QueryRow(ctx, BoardView+`SELECT t.row_version,coalesce(e.ticket,r.record,json_build_object('type',cap.task_type,'completion_gate','work_completed'))
 FROM ticket_work t LEFT JOIN edits e ON e.ticket_id=t.id
 LEFT JOIN legacy_records r ON r.workspace_id=$1 AND r.collection='tickets' AND r.source_id=t.id::text AND r.record->>'project_id'=$2::uuid::text
 LEFT JOIN owner_captures cap ON cap.workspace_id=$1 AND cap.project_id=$2 AND cap.id=t.id
 WHERE t.workspace_id=$1 AND t.project_id=$2 AND t.id=$3 AND t.session_id IS NULL AND t.state IN ('todo','in_progress')
 AND (r.record IS NOT NULL OR cap.id IS NOT NULL) AND NOT EXISTS(SELECT FROM executions x WHERE x.workspace_id=$1 AND x.project_id=$2 AND x.ticket_id=$3 AND x.state='active')
 FOR UPDATE OF t`, a.WorkspaceID, a.ProjectID, a.ID).Scan(&version, &raw)
	if err != nil {
		return err
	}
	if version != expected.RowVersion {
		return pgx.ErrNoRows
	}
	var ticket struct {
		Type       string
		Gate       string `json:"completion_gate"`
		Archived   bool
		Hidden     bool `json:"board_archive"`
		Definition struct {
			Acceptance []struct {
				ID       string
				Required bool
			}
		}
	}
	if err = json.Unmarshal(raw, &ticket); err != nil {
		return err
	}
	if ticket.Archived || ticket.Hidden || ticket.Type != "general" || ticket.Gate != "work_completed" {
		return pgx.ErrNoRows
	}
	for _, ac := range ticket.Definition.Acceptance {
		if ac.Required && strings.TrimSpace(evidence[ac.ID]) == "" {
			return pgx.ErrNoRows
		}
	}
	rows, err := q.db.Query(ctx, parentResults, a.WorkspaceID, a.ProjectID, a.ID)
	if err != nil {
		return err
	}
	children := map[string]string{}
	for rows.Next() {
		var id, result string
		if err = rows.Scan(&id, &result); err != nil {
			rows.Close()
			return err
		}
		if result == "" {
			rows.Close()
			return pgx.ErrNoRows
		}
		children[id] = result
	}
	if err = rows.Err(); err != nil {
		return err
	}
	if len(children) == 0 {
		return pgx.ErrNoRows
	}
	current, err := q.LiveContext(ctx, a)
	if err != nil {
		return err
	}
	if current.SnapshotID != expected.SnapshotID || current.RowVersion != version {
		return pgx.ErrNoRows
	}
	_, err = q.db.Exec(ctx, `INSERT INTO group_decisions(workspace_id,project_id,ticket_id,session_id,summary,evidence,children,version) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, a.WorkspaceID, a.ProjectID, a.ID, sid, summary, evidence, children, version+1)
	if err != nil {
		return err
	}
	var updated int64
	err = q.db.QueryRow(ctx, "UPDATE ticket_work SET state='done',row_version=row_version+1 WHERE workspace_id=$1 AND project_id=$2 AND id=$3 AND row_version=$4 RETURNING row_version", a.WorkspaceID, a.ProjectID, a.ID, version).Scan(&updated)
	if err == nil && updated != expected.RowVersion+1 {
		return pgx.ErrNoRows
	}
	return err
}
