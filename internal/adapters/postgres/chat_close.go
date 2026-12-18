package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/zxy920319/witchup/internal/remote"
)

// ChatClose records an authorized agent's attestation, never an owner login
// or a verified completion. No descendants or execution records are changed.
func (q *Queries) ChatClose(ctx context.Context, c Command, in remote.Request) (Reply, []Message, error) {
	bad := func(err error) (Reply, []Message, error) { return Reply{}, nil, err }
	w, p, id := c.WorkspaceID, c.ProjectID, in.Object
	if id == uuid.Nil || in.Version < 1 || in.Execution != uuid.Nil || len(in.Merges) != 0 || len(in.Evidence) != 0 || in.Ticket != uuid.Nil || c.SessionID == nil {
		return bad(ErrInvalidCommand)
	}
	if err := q.LockTicketProject(ctx, w, p, true); err != nil {
		return bad(err)
	}
	var key string
	err := q.db.QueryRow(ctx, `SELECT n.ticket_key FROM ticket_work t JOIN ticket_numbers n USING(workspace_id,project_id)
 WHERE t.workspace_id=$1 AND t.project_id=$2 AND t.id=$3 AND n.ticket_id=t.id AND t.row_version=$4 AND t.state<>'done' FOR UPDATE OF t`, w, p, id, in.Version).Scan(&key)
	if err != nil {
		return bad(err)
	}
	e := BoardEdit{Project: p, ID: id, Version: in.Version, Placement: &Placement{Lane: "done"}}
	state, warnings, err := q.ownerWarnings(ctx, w, e)
	if err != nil {
		return bad(err)
	}
	sort.Strings(warnings)
	preview := in.Kind == "force_close_preview"
	audit := map[string]any{"kind": in.Kind, "ticket_key": key, "previous_state": state, "version": in.Version, "warnings": warnings, "verified": false, "cascade": false}
	if preview {
		if in.Source != "" || in.Summary != "" || len(in.Task) != 0 {
			return bad(ErrInvalidCommand)
		}
		audit["preview"] = c.Key
	} else {
		var attestation struct {
			TicketKey  string `json:"ticket_key"`
			Authorized bool   `json:"owner_authorized"`
		}
		if json.Unmarshal(in.Task, &attestation) != nil || !attestation.Authorized || attestation.TicketKey != key {
			return bad(ErrInvalidCommand)
		}
		prior, err := uuid.Parse(in.Source)
		note := strings.TrimSpace(in.Summary)
		if in.Kind != "force_close" || err != nil || note == "" || len(note) > 1024 || strings.ContainsRune(note, 0) {
			return bad(ErrInvalidCommand)
		}
		var raw []byte
		err = q.db.QueryRow(ctx, `SELECT response FROM command_receipts WHERE workspace_id=$1 AND project_id=$2 AND actor_id=$3 AND session_id=$4 AND request_key=$5
 AND operation='POST /remote/v1/manage/force_close_preview/'||$6::uuid::text AND recorded_at>clock_timestamp()-interval '15 minutes'`, w, p, c.ActorID, *c.SessionID, prior, id).Scan(&raw)
		if err != nil {
			return bad(err)
		}
		var old struct {
			Context struct {
				Version  int64
				Warnings []string
				Key      string `json:"ticket_key"`
			}
		}
		if json.Unmarshal(raw, &old) != nil || old.Context.Version != in.Version || old.Context.Key != key || !slices.Equal(old.Context.Warnings, warnings) {
			return bad(pgx.ErrNoRows)
		}
		audit["confirmation"] = note
		audit["authorization_kind"] = "agent_relayed"
		audit["preview"] = prior
		label := fmt.Sprintf("Chat authorization relayed by agent %s · not verified · %s · %s", c.SessionID, note, strings.Join(warnings, ", "))
		if err = q.recordOwnerMove(ctx, w, c.ActorID, e, state, label); err != nil {
			return bad(err)
		}
		state = "done"
		in.Version++
	}
	data, _ := json.Marshal(audit)
	body, err := json.Marshal(remote.Response{Session: *c.SessionID, Ticket: &id, TicketKey: key, Version: in.Version, State: state, Context: data})
	return Reply{Status: 200, Body: body}, nil, err
}
