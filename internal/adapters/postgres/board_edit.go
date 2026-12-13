package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// BoardEdits returns only explicit owner writes. Reading a context also creates
// snapshots, so latest-by-time alone cannot authorize an edit. Receipts bind
// the authenticated command to its immutable result in the same transaction.
const BoardEdits = `SELECT DISTINCT ON (s.ticket_id) s.ticket_id, s.canonical_json::json->'ticket' AS ticket
 FROM command_receipts cr JOIN context_snapshots s
 ON s.workspace_id=cr.workspace_id AND s.project_id=cr.project_id AND s.id::text=cr.etag
 JOIN actors a ON a.workspace_id=cr.workspace_id AND a.id=cr.actor_id AND a.role='owner'
 WHERE cr.workspace_id=$1 AND cr.project_id=$2 AND cr.session_id IS NULL
 AND cr.operation='POST /app/board/edit/'||s.ticket_id::text
 ORDER BY s.ticket_id,(s.canonical_json::json->'ticket'->>'task_version')::bigint DESC`

// BoardEditable is the same predicate for the list and the locked write.
// Do not change scope accepted by a closed ancestor.
const BoardEditable = `w.state IN ('todo','backlog') AND w.session_id IS NULL
 AND (r.source_id IS NOT NULL OR c.id IS NOT NULL) AND NOT coalesce((r.record->>'archived')::boolean,false)
 AND NOT EXISTS(SELECT FROM legacy_ticket_links child WHERE child.workspace_id=w.workspace_id AND child.project_id=w.project_id AND child.parent_ticket_id=w.id)
 AND NOT EXISTS(SELECT FROM executions x WHERE x.workspace_id=w.workspace_id AND x.project_id=w.project_id AND x.ticket_id=w.id)
 AND NOT EXISTS(
 WITH RECURSIVE parents(id) AS (
 SELECT parent_ticket_id FROM legacy_ticket_links WHERE workspace_id=w.workspace_id AND project_id=w.project_id AND ticket_id=w.id
 UNION
 SELECT l.parent_ticket_id FROM parents a JOIN legacy_ticket_links l ON l.workspace_id=w.workspace_id AND l.project_id=w.project_id AND l.ticket_id=a.id)
 SELECT FROM parents a JOIN ticket_work parent ON parent.workspace_id=w.workspace_id AND parent.project_id=w.project_id AND parent.id=a.id
 LEFT JOIN legacy_records lr ON lr.workspace_id=w.workspace_id AND lr.collection='tickets' AND lr.source_id=a.id::text
 WHERE parent.state IN ('cancelled','done') OR coalesce((lr.record->>'archived')::boolean,false))`

type BoardEdit struct {
	ID, Project, Request         uuid.UUID
	Version                      int64
	Title, Description, Priority string
	Tags                         []string
}

func (e BoardEdit) Valid() bool {
	if e.ID == uuid.Nil || e.Project == uuid.Nil || e.Request == uuid.Nil || e.Version < 1 || strings.TrimSpace(e.Title) == "" || utf8.RuneCountInString(e.Title) > 200 || strings.ContainsAny(e.Title, "\x00\n\r") || strings.ContainsRune(e.Description, 0) || e.Tags == nil || len(e.Tags) > 20 {
		return false
	}
	switch e.Priority {
	case "", "P0", "P1", "P2", "P3":
	default:
		return false
	}
	seen := map[string]bool{}
	for _, v := range e.Tags {
		if strings.TrimSpace(v) == "" || strings.ContainsAny(v, "\x00\r\n") || utf8.RuneCountInString(v) > 50 || seen[v] {
			return false
		}
		seen[v] = true
	}
	return true
}

// ApplyBoardEdit runs inside ExecuteOnce. Neither historical definitions nor
// capture titles used for idempotent creation are updated.
func (q *Queries) ApplyBoardEdit(ctx context.Context, w uuid.UUID, e BoardEdit) (Reply, []Message, error) {
	var imported bool
	err := q.db.QueryRow(ctx, `SELECT r.source_id IS NOT NULL FROM ticket_work w
 JOIN projects p ON p.workspace_id=w.workspace_id AND p.id=w.project_id
 LEFT JOIN legacy_records r ON r.workspace_id=w.workspace_id AND r.collection='tickets' AND r.source_id=w.id::text AND r.record->>'project_id'=w.project_id::text
 LEFT JOIN owner_captures c ON (c.workspace_id,c.project_id,c.id)=(w.workspace_id,w.project_id,w.id)
 WHERE w.workspace_id=$1 AND w.project_id=$2 AND w.id=$3 AND w.row_version=$4
 AND NOT p.archived AND `+BoardEditable+`
 FOR SHARE OF p FOR UPDATE OF w`, w, e.Project, e.ID, e.Version).Scan(&imported)
	if err != nil {
		return Reply{}, nil, err
	}
	base := map[string]json.RawMessage{}
	arg := RemoteContextParams{WorkspaceID: w, ProjectID: e.Project, ID: e.ID}
	current, err := q.LiveContext(ctx, arg)
	if err == nil {
		if err = json.Unmarshal([]byte(current.CanonicalJson), &base); err != nil {
			return Reply{}, nil, err
		}
	} else if !imported && errors.Is(err, pgx.ErrNoRows) {
		// A quick capture has no execution requirements. Editing does not make it ready.
		base["ready"] = json.RawMessage("false")
		base["ticket"], _ = json.Marshal(map[string]any{"id": e.ID, "project_id": e.Project, "type": "general"})
	} else {
		return Reply{}, nil, err
	}
	ticket := map[string]json.RawMessage{}
	if err = json.Unmarshal(base["ticket"], &ticket); err != nil || ticket == nil {
		return Reply{}, nil, ErrInvalidCommand
	}
	definition := map[string]json.RawMessage{}
	if raw := ticket["definition"]; len(raw) > 0 && string(raw) != "null" {
		if err = json.Unmarshal(raw, &definition); err != nil {
			return Reply{}, nil, err
		}
	}
	var version int64
	if v := ticket["task_version"]; len(v) > 0 && string(v) != "null" {
		if err = json.Unmarshal(v, &version); err != nil {
			return Reply{}, nil, err
		}
	}
	definition["description"], _ = json.Marshal(e.Description)
	ticket["definition"], _ = json.Marshal(definition)
	ticket["title"], _ = json.Marshal(strings.TrimSpace(e.Title))
	ticket["priority"], _ = json.Marshal(e.Priority)
	ticket["tags"], _ = json.Marshal(e.Tags)
	ticket["task_version"], _ = json.Marshal(version + 1)
	base["ticket"], _ = json.Marshal(ticket)
	raw, err := json.Marshal(base)
	if err != nil || len(raw) > 524288 {
		return Reply{}, nil, ErrInvalidCommand
	}
	id := uuid.New()
	_, err = q.db.Exec(ctx, `INSERT INTO context_snapshots(workspace_id,project_id,ticket_id,id,canonical_json,digest)
 VALUES($1,$2,$3,$4,$5,encode(sha256(convert_to($5,'UTF8')),'hex'))`, w, e.Project, e.ID, id, string(raw))
	if err != nil {
		return Reply{}, nil, err
	}
	_, err = q.db.Exec(ctx, "UPDATE ticket_work SET row_version=row_version+1 WHERE workspace_id=$1 AND project_id=$2 AND id=$3", w, e.Project, e.ID)
	return Reply{Status: 204, ETag: id.String()}, nil, err
}
