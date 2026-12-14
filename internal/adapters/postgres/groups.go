package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"strings"
)

func (q *Queries) CloseGroups(ctx context.Context, a RemoteContextParams, sid uuid.UUID, summary string, evidence map[string]string) error {
	explicit := summary != ""
	seen := map[uuid.UUID]bool{}
	for !seen[a.ID] {
		seen[a.ID] = true
		if !explicit {
			var parent uuid.UUID
			err := q.db.QueryRow(ctx, BoardView+"SELECT parent_ticket_id FROM board_links WHERE ticket_id=$3 AND parent_ticket_id IS NOT NULL", a.WorkspaceID, a.ProjectID, a.ID).Scan(&parent)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}
			a.ID = parent
		}
		var version int64
		var raw []byte
		var manual bool
		err := q.db.QueryRow(ctx, BoardView+`SELECT t.row_version,coalesce(e.ticket,r.record,json_build_object('type','general','completion_gate','work_completed')),
 EXISTS(SELECT FROM manual_reviews m WHERE m.workspace_id=$1 AND m.project_id=$2 AND m.ticket_id=$3)
 FROM ticket_work t LEFT JOIN edits e ON e.ticket_id=t.id
 LEFT JOIN legacy_records r ON r.workspace_id=$1 AND r.collection='tickets' AND r.source_id=t.id::text AND r.record->>'project_id'=$2::uuid::text
 LEFT JOIN owner_captures cap ON cap.workspace_id=$1 AND cap.project_id=$2 AND cap.id=t.id
 WHERE t.workspace_id=$1 AND t.project_id=$2 AND t.id=$3 AND t.session_id IS NULL AND t.state IN ('todo','in_progress')
 AND (r.record IS NOT NULL OR cap.id IS NOT NULL) AND NOT EXISTS(SELECT FROM executions x WHERE x.workspace_id=$1 AND x.project_id=$2 AND x.ticket_id=$3 AND x.state='active')
 FOR UPDATE OF t`, a.WorkspaceID, a.ProjectID, a.ID).Scan(&version, &raw, &manual)
		if errors.Is(err, pgx.ErrNoRows) && !explicit {
			return nil
		}
		if err != nil {
			return err
		}
		var ticket struct {
			Type       string
			Gate       string `json:"completion_gate"`
			Manual     bool   `json:"manual_acceptance"`
			Archived   bool
			Hidden     bool `json:"board_archive"`
			Definition struct {
				Acceptance []struct {
					ID, Text, Verification string
					Required               bool
				}
				Dependencies []uuid.UUID `json:"depends_on_ids"`
			}
		}
		if err = json.Unmarshal(raw, &ticket); err != nil {
			return err
		}
		blocked := manual || ticket.Manual || ticket.Archived || ticket.Hidden || ticket.Type != "general" || ticket.Gate != "work_completed"
		for _, ac := range ticket.Definition.Acceptance {
			if ac.Verification == "human" || strings.Contains(ac.Text, "用户亲自验收") || strings.Contains(ac.Text, "必须人工验收") || strings.Contains(ac.Text, "用户明确验收") {
				blocked = true
			}
			if ac.Required && strings.TrimSpace(evidence[ac.ID]) == "" {
				blocked = true
			}
		}
		if !explicit && (len(ticket.Definition.Acceptance) > 0 || len(ticket.Definition.Dependencies) > 0) {
			return nil
		}
		if blocked {
			if explicit {
				return pgx.ErrNoRows
			}
			return nil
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
			if _, err = uuid.Parse(result); err != nil {
				blocked = true
			}
			children[id] = result
		}
		if err = rows.Err(); err != nil {
			return err
		}
		if blocked || len(children) == 0 {
			if explicit {
				return pgx.ErrNoRows
			}
			return nil
		}
		if !explicit {
			summary = "Required child results verified"
		}
		_, err = q.db.Exec(ctx, `INSERT INTO group_decisions(workspace_id,project_id,ticket_id,session_id,summary,evidence,children,version) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, a.WorkspaceID, a.ProjectID, a.ID, sid, summary, evidence, children, version+1)
		if err != nil {
			return err
		}
		_, err = q.db.Exec(ctx, "UPDATE ticket_work SET state='done',row_version=row_version+1 WHERE workspace_id=$1 AND project_id=$2 AND id=$3", a.WorkspaceID, a.ProjectID, a.ID)
		if err != nil {
			return err
		}
		explicit = false
		evidence = map[string]string{}
	}
	return ErrInvalidCommand
}
