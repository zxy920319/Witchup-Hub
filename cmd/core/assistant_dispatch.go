package main

import (
	"encoding/json"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	db "github.com/zxy920319/witchup/internal/adapters/postgres"
	"net/http"
)

// A dispatch is permission to request one specific revision, never an execution.
// A future consumer must recheck the same conditions before claiming work.
func developmentReady(raw string) bool {
	var req db.Requirements
	return json.Unmarshal([]byte(raw), &req) == nil && req.Ready != nil && *req.Ready && req.Leaf &&
		(req.Ticket.Type == "general" || req.Ticket.Type == "code") && len(req.Ticket.Definition.Acceptance) > 0
}

func (s *ownerServer) dispatch(w http.ResponseWriter, r *http.Request, tx pgx.Tx, in assistantInput, owner uuid.UUID) {
	ctx := r.Context()
	ws, p, t := s.store.Workspace, in.ProjectID, in.TicketID
	fail := func(reason string) {
		w.WriteHeader(409)
		json.NewEncoder(w).Encode(map[string]string{"reason": reason})
	}
	done := func(state string) {
		if tx.Commit(ctx) != nil {
			w.WriteHeader(503)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"requestId": in.RequestID, "state": state})
	}
	if t == uuid.Nil || in.RequestID == uuid.Nil || owner == uuid.Nil {
		w.WriteHeader(400)
		return
	}
	if in.Action == "cancelDevelopment" {
		tag, err := tx.Exec(ctx, `UPDATE assistant_dispatches SET state='cancelled' WHERE workspace_id=$1 AND project_id=$2 AND ticket_id=$3 AND request_id=$4 AND requested_by=$5 AND state IN ('queued','cancelled')`, ws, p, t, in.RequestID, owner)
		if err != nil || tag.RowsAffected() != 1 {
			fail("changed")
			return
		}
		done("cancelled")
		return
	}
	if !in.ConfirmDevelopment || in.Agent != "codex" || in.LeaseID == uuid.Nil || in.DeviceID == uuid.Nil || in.SnapshotID == uuid.Nil {
		w.WriteHeader(400)
		return
	}
	var online bool
	err := tx.QueryRow(ctx, `SELECT development AND revoked_at IS NULL AND expires_at>clock_timestamp() AND lease_id=$4 FROM assistant_devices WHERE workspace_id=$1 AND project_id=$2 AND device_id=$3 FOR UPDATE`, ws, p, in.DeviceID, in.LeaseID).Scan(&online)
	if err != nil || !online {
		fail("offline")
		return
	}
	var version int64
	err = tx.QueryRow(ctx, `SELECT row_version FROM ticket_work WHERE workspace_id=$1 AND project_id=$2 AND id=$3 AND session_id IS NULL AND state='todo' AND EXISTS(SELECT FROM projects WHERE workspace_id=$1 AND id=$2 AND NOT archived) FOR UPDATE`, ws, p, t).Scan(&version)
	if err != nil || version != in.TicketVersion {
		fail("changed")
		return
	}
	current, err := db.New(tx).LiveContext(ctx, db.RemoteContextParams{WorkspaceID: ws, ProjectID: p, ID: t})
	if err != nil || current.SnapshotID != in.SnapshotID {
		fail("changed")
		return
	}
	if !developmentReady(current.CanonicalJson) {
		fail("blocked")
		return
	}
	_, err = tx.Exec(ctx, `UPDATE assistant_dispatches a SET state='expired' WHERE workspace_id=$1 AND project_id=$2 AND ticket_id=$3 AND state='queued' AND (expires_at<=clock_timestamp() OR snapshot_id<>$4 OR ticket_version<>$5 OR NOT EXISTS(SELECT FROM assistant_devices d WHERE d.workspace_id=$1 AND d.project_id=$2 AND d.device_id=a.device_id AND d.lease_id=a.lease_id AND d.development AND d.revoked_at IS NULL AND d.expires_at>clock_timestamp()))`, ws, p, t, in.SnapshotID, version)
	if err != nil {
		w.WriteHeader(503)
		return
	}
	var state string
	err = tx.QueryRow(ctx, `INSERT INTO assistant_dispatches AS a(request_id,workspace_id,project_id,ticket_id,device_id,lease_id,snapshot_id,ticket_version,requested_by,agent)
 SELECT $1,$2,$3,$4,$5,$6,$7,$8,$9,'codex' FROM assistant_devices WHERE workspace_id=$2 AND project_id=$3 AND device_id=$5 AND lease_id=$6 AND expires_at>clock_timestamp() AND development AND revoked_at IS NULL
 ON CONFLICT(request_id) DO UPDATE SET request_id=a.request_id
 WHERE (a.workspace_id,a.project_id,a.ticket_id,a.device_id,a.lease_id,a.snapshot_id,a.ticket_version,a.requested_by) = ($2,$3,$4,$5,$6,$7,$8,$9)
 RETURNING state`, in.RequestID, ws, p, t, in.DeviceID, in.LeaseID, in.SnapshotID, version, owner).Scan(&state)
	if err != nil {
		fail("duplicate")
		return
	}
	done(state)
}
