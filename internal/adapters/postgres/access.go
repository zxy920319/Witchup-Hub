package postgres

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/zxy920319/WuMode-Hub/internal/remote"
	"strings"
	"time"
)

// An agent can propose changes only to its own session, grant or device.
// The authenticated owner receives any new secret directly, never via history.
func (q *Queries) RequestAccess(ctx context.Context, c Command, in remote.Request, grant, device uuid.UUID) (Reply, []Message, error) {
	if in.Object == uuid.Nil || strings.TrimSpace(in.Summary) == "" || len(in.Summary) > 1024 {
		return Reply{}, nil, ErrInvalidCommand
	}
	var proposal GrantRequest
	switch in.Source {
	case "issue":
		if json.Unmarshal(in.Task, &proposal) != nil || proposal.Project != c.ProjectID || proposal.Session != *c.SessionID || len(proposal.Scopes) == 0 || !proposal.Expires.After(time.Now()) {
			return Reply{}, nil, ErrInvalidCommand
		}
	case "revoke", "revoke_device":
		if len(in.Task) != 0 {
			return Reply{}, nil, ErrInvalidCommand
		}
	default:
		return Reply{}, nil, ErrInvalidCommand
	}
	payload, err := json.Marshal(proposal)
	if err != nil {
		return Reply{}, nil, ErrInvalidCommand
	}
	var id uuid.UUID
	err = q.db.QueryRow(ctx, `INSERT INTO access_requests(workspace_id,project_id,session_id,id,source_grant,device_id,action,proposal,reason)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) ON CONFLICT DO NOTHING RETURNING id`, c.WorkspaceID, c.ProjectID, *c.SessionID, in.Object, grant, device, in.Source, payload, in.Summary).Scan(&id)
	if err != nil {
		return Reply{}, nil, err
	}
	b, _ := json.Marshal(remote.Response{Session: *c.SessionID, State: "pending"})
	return Reply{Status: 200, Body: b}, nil, nil
}

func (g Grants) ReviewAccess(ctx context.Context, owner, id uuid.UUID, decision string) (any, error) {
	var a struct {
		ID, Project, Session, Grant, Device uuid.UUID
		Action, Reason                      string
		Proposal                            json.RawMessage
		Expires                             time.Time
	}
	err := g.ownerChange(ctx, owner, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT id,project_id,session_id,source_grant,device_id,action,reason,proposal,expires_at
  FROM access_requests WHERE workspace_id=$1 AND id=$2 AND decision IS NULL AND expires_at>clock_timestamp()`, g.Workspace, id).
			Scan(&a.ID, &a.Project, &a.Session, &a.Grant, &a.Device, &a.Action, &a.Reason, &a.Proposal, &a.Expires)
	})
	if err != nil {
		return nil, err
	}
	if decision == "inspect" {
		return a, nil
	}
	if decision != "approve" && decision != "deny" {
		return nil, ErrGrant
	}
	// Consume and apply in one transaction. Failure leaves the request pending.
	g.consume = func(tx pgx.Tx) error {
		var done uuid.UUID
		return tx.QueryRow(ctx, `UPDATE access_requests r SET decision=$3,owner_session=$4,decided_at=clock_timestamp()
  WHERE r.workspace_id=$1 AND r.id=$2 AND decision IS NULL AND expires_at>clock_timestamp()
  AND ($3='deny' OR EXISTS(SELECT FROM agent_grants g JOIN execution_devices d ON d.workspace_id=g.workspace_id AND d.id=r.device_id
  WHERE g.workspace_id=r.workspace_id AND g.id=r.source_grant AND g.revoked_at IS NULL AND g.expires_at>clock_timestamp()
  AND d.revoked_at IS NULL)) RETURNING r.id`, g.Workspace, id, decision, owner).Scan(&done)
	}
	if decision == "deny" {
		return decision, g.ownerChange(ctx, owner, func(pgx.Tx) error { return nil })
	}
	switch a.Action {
	case "revoke":
		return decision, g.RevokeGrant(ctx, owner, a.Grant)
	case "revoke_device":
		return decision, g.RevokeDevice(ctx, owner, a.Device)
	case "issue":
		var req GrantRequest
		if json.Unmarshal(a.Proposal, &req) != nil || req.Session != a.Session || req.Project != a.Project {
			return nil, ErrGrant
		}
		gid, token, err := g.Issue(ctx, owner, req)
		if err != nil {
			return nil, err
		}
		return map[string]any{"id": gid, "token": token}, nil
	}
	return nil, ErrGrant
}
