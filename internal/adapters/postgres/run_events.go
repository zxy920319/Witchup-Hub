package postgres

import (
	"context"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/zxy920319/witchup/internal/core/repository"
	"github.com/zxy920319/witchup/internal/remote"
	"strings"
)

// Acknowledging a new snapshot keeps the original execution binding immutable.
func (q *Queries) CheckRun(ctx context.Context, t RemoteContextParams, sid, run, snapshot uuid.UUID) (uuid.UUID, error) {
	var initial uuid.UUID
	err := q.db.QueryRow(ctx, `SELECT e.snapshot_id FROM executions e
 WHERE (workspace_id,project_id,ticket_id,id,session_id)=($1,$2,$3,$4,$5) AND state='active'
 AND coalesce((SELECT acknowledged FROM run_events WHERE workspace_id=$1 AND project_id=$2 AND ticket_id=$3 AND execution_id=$4 AND acknowledged IS NOT NULL ORDER BY version DESC LIMIT 1),e.snapshot_id)=$6 FOR SHARE`, t.WorkspaceID, t.ProjectID, t.ID, run, sid, snapshot).Scan(&initial)
	return initial, err
}

// EffectiveTarget is shared by start, retarget and delivery verification.
func (r Requirements) EffectiveTarget(fallback string) string {
	if r.Ticket.Target != "" {
		return r.Ticket.Target
	}
	if r.Inherited != "" {
		return r.Inherited
	}
	return fallback
}

func (q *Queries) ControlRun(ctx context.Context, t RemoteContextParams, sid uuid.UUID, kind string, in remote.Request, req Requirements) (string, error) {
	if strings.TrimSpace(in.Summary) == "" || len(in.Summary) > 2048 || in.Execution == uuid.Nil {
		return "", ErrInvalidCommand
	}
	w, p, id := t.WorkspaceID, t.ProjectID, t.ID
	if _, err := q.lockLiveSession(ctx, lockLiveSessionParams{WorkspaceID: w, ProjectID: p, ID: sid}); err != nil {
		return "", err
	}
	var state string
	err := q.db.QueryRow(ctx, `SELECT t.state FROM ticket_work t JOIN executions e USING(workspace_id,project_id,session_id,assignment_epoch)
 WHERE t.workspace_id=$1 AND t.project_id=$2 AND t.id=$3 AND t.row_version=$4 AND t.session_id=$5 AND e.ticket_id=t.id AND e.id=$6 AND e.state='active' AND t.state IN ('in_progress','blocked') FOR UPDATE OF t,e`, w, p, id, in.Version, sid, in.Execution).Scan(&state)
	if err != nil {
		return "", err
	}
	previous := req.EffectiveTarget("")
	var target, recipient, ack any
	switch kind {
	case "block":
		if state != "in_progress" {
			return "", pgx.ErrNoRows
		}
		state = "blocked"
	case "resume":
		if state != "blocked" {
			return "", pgx.ErrNoRows
		}
		if _, err = q.CheckRun(ctx, t, sid, in.Execution, in.Snapshot); err != nil {
			return "", err
		}
		state = "in_progress"
	case "ack":
		ack = in.Snapshot
	case "retarget":
		if req.Ticket.Type != "code" || !repository.ValidBranch(in.Target) || in.Target == req.Ticket.Branch {
			return "", ErrInvalidCommand
		}
		if previous == "" {
			b, err := q.CurrentBinding(ctx, w, p)
			if err != nil {
				return "", err
			}
			previous = b.Branch
		}
		if in.Target == previous {
			return "", ErrInvalidCommand
		}
		target = in.Target
	case "handoff":
		if in.Recipient == uuid.Nil || sid == in.Recipient {
			return "", ErrInvalidCommand
		}
		if _, err = q.lockLiveSession(ctx, lockLiveSessionParams{WorkspaceID: w, ProjectID: p, ID: in.Recipient}); err != nil {
			return "", err
		}
		if _, err = q.db.Exec(ctx, "UPDATE executions SET state='handed_off',ended_at=clock_timestamp() WHERE workspace_id=$1 AND project_id=$2 AND id=$3", w, p, in.Execution); err != nil {
			return "", err
		}
		recipient = in.Recipient
		state = "todo"
	default:
		return "", ErrInvalidCommand
	}
	_, err = q.db.Exec(ctx, `INSERT INTO run_events(workspace_id,project_id,ticket_id,version,execution_id,session_id,kind,reason,previous_target,target,recipient,acknowledged) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`, w, p, id, in.Version+1, in.Execution, sid, kind, in.Summary, previous, target, recipient, ack)
	if err != nil {
		return "", err
	}
	_, err = q.db.Exec(ctx, `UPDATE ticket_work SET state=$4,row_version=row_version+1,session_id=coalesce($5::uuid,session_id),assignment_epoch=assignment_epoch+CASE WHEN $5 IS NULL THEN 0 ELSE 1 END WHERE workspace_id=$1 AND project_id=$2 AND id=$3`, w, p, id, state, recipient)
	return state, err
}
