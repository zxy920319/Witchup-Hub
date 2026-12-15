package postgres

import (
	"context"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"slices"
	"strings"
)

type Placement struct {
	DefectOverrides map[uuid.UUID][]string `json:",omitempty"`
	Descendants     map[uuid.UUID]int64    `json:",omitempty"`
	Note            string                 `json:",omitempty"`
	Lane            string                 `json:",omitempty"`
	SourceLane      string                 `json:",omitempty"`
	Anchor          uuid.UUID
	After           bool
	Expected        []uuid.UUID
}

const EffectiveRank = "coalesce(pos.position,(ed.ticket->>'board_rank')::bigint,0)"
const PositionJoin = " LEFT JOIN board_positions pos ON (pos.workspace_id,pos.project_id,pos.ticket_id)=(w.workspace_id,w.project_id,w.id) "
const PositionOrder = EffectiveRank + ",c.created_at DESC NULLS LAST,r.ordinal,w.id"

// Project lock and the source edit predicate have already been checked. A
// position is presentation metadata and never advances a requirement version.
func (q *Queries) place(ctx context.Context, w uuid.UUID, e BoardEdit) (Reply, []Message, error) {
	p := e.Placement
	if p.Anchor == e.ID || e.Move || e.Create || e.Rank != nil || len(p.Expected) > 100000 {
		return Reply{}, nil, ErrInvalidCommand
	}
	rows, err := q.db.Query(ctx, BoardView+`SELECT w.id FROM ticket_work w
 LEFT JOIN edits ed ON ed.ticket_id=w.id
 LEFT JOIN board_links l ON l.ticket_id=w.id
 LEFT JOIN legacy_records r ON r.workspace_id=w.workspace_id AND r.collection='tickets' AND r.source_id=w.id::text AND r.record->>'project_id'=w.project_id::text
 LEFT JOIN owner_captures c ON (c.workspace_id,c.project_id,c.id)=(w.workspace_id,w.project_id,w.id)`+PositionJoin+`
 WHERE w.workspace_id=$1 AND w.project_id=$2 AND w.state=(SELECT state FROM ticket_work WHERE workspace_id=$1 AND project_id=$2 AND id=$3)
 AND l.parent_ticket_id IS NOT DISTINCT FROM (SELECT parent_ticket_id FROM board_links WHERE ticket_id=$3)
 ORDER BY `+PositionOrder+` FOR UPDATE OF w`, w, e.Project, e.ID)
	if err != nil {
		return Reply{}, nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return Reply{}, nil, err
	}
	if !slices.Equal(ids, p.Expected) {
		return Reply{}, nil, pgx.ErrNoRows
	}
	i := slices.Index(ids, e.ID)
	if i < 0 {
		return Reply{}, nil, pgx.ErrNoRows
	}
	ids = slices.Delete(ids, i, i+1)
	j := slices.Index(ids, p.Anchor)
	if j < 0 {
		return Reply{}, nil, pgx.ErrNoRows
	}
	if p.After {
		j++
	}
	ids = slices.Insert(ids, j, e.ID)
	_, err = q.db.Exec(ctx, `INSERT INTO board_positions(workspace_id,project_id,ticket_id,position)
 SELECT $1,$2,id,ord FROM unnest($3::uuid[]) WITH ORDINALITY t(id,ord)
 ON CONFLICT(workspace_id,project_id,ticket_id) DO UPDATE SET position=excluded.position`, w, e.Project, ids)
	return Reply{Status: 204, ETag: e.Request.String()}, nil, err
}

// BoardLane groups actual lifecycle states. It is never stored separately.
const BoardLane = "CASE WHEN w.state IN ('todo','backlog') THEN 'todo' WHEN w.state IN ('done','cancelled') THEN 'done' ELSE 'in_progress' END"

func validLane(s string) bool { return s == "todo" || s == "in_progress" || s == "done" }

// ArrangeOwnerCard runs in the owner transaction. Lock the project, source
// and target lane and compare their snapshot before changing display order.
func (q *Queries) ArrangeOwnerCard(ctx context.Context, w, actor uuid.UUID, e BoardEdit) (Reply, []Message, error) {
	p := e.Placement
	if p == nil || p.Lane == "" || !e.Valid() || p.Anchor == e.ID || len(p.Note) > 8000 || strings.ContainsRune(p.Note, 0) {
		return Reply{}, nil, ErrInvalidCommand
	}
	var locked uuid.UUID
	if err := q.db.QueryRow(ctx, "SELECT id FROM projects WHERE workspace_id=$1 AND id=$2 AND NOT archived FOR UPDATE", w, e.Project).Scan(&locked); err != nil {
		return Reply{}, nil, err
	}
	rows, err := q.db.Query(ctx, BoardView+`SELECT w.id, w.row_version, `+BoardLane+` FROM ticket_work w
 LEFT JOIN edits ed ON ed.ticket_id=w.id
 LEFT JOIN legacy_records r ON r.workspace_id=w.workspace_id AND r.collection='tickets' AND r.source_id=w.id::text AND r.record->>'project_id'=w.project_id::text
 LEFT JOIN owner_captures c ON (c.workspace_id,c.project_id,c.id)=(w.workspace_id,w.project_id,w.id)`+PositionJoin+`
 WHERE w.workspace_id=$1 AND w.project_id=$2 AND (w.id=$3 OR `+BoardLane+`=$4)
 ORDER BY `+PositionOrder+` FOR UPDATE OF w`, w, e.Project, e.ID, p.Lane)
	if err != nil {
		return Reply{}, nil, err
	}
	defer rows.Close()
	var ids []uuid.UUID
	found := false
	for rows.Next() {
		var id uuid.UUID
		var version int64
		var lane string
		if err = rows.Scan(&id, &version, &lane); err != nil {
			return Reply{}, nil, err
		}
		if id == e.ID {
			found = version == e.Version && lane == p.SourceLane
		}
		if lane == p.Lane {
			ids = append(ids, id)
		}
	}
	if err = rows.Err(); err != nil {
		return Reply{}, nil, err
	}
	if !found || !slices.Equal(ids, p.Expected) {
		return Reply{}, nil, pgx.ErrNoRows
	}
	if i := slices.Index(ids, e.ID); i >= 0 {
		ids = slices.Delete(ids, i, i+1)
	}
	j := len(ids)
	if p.Anchor != uuid.Nil {
		j = slices.Index(ids, p.Anchor)
		if j < 0 {
			return Reply{}, nil, pgx.ErrNoRows
		}
		if p.After {
			j++
		}
	}
	ids = slices.Insert(ids, j, e.ID)
	if p.SourceLane != p.Lane {
		var children []BoardEdit
		if p.Lane == "done" {
			children, err = q.lockGroup(ctx, w, e)
			if err != nil {
				return Reply{}, nil, err
			}
		}
		// Keep the parent open during descendant validation. ExecuteOnce rolls
		// back every decision if any member fails its lifecycle checks.
		for _, child := range children {
			if err := q.ownerTransition(ctx, w, actor, child, e.ID); err != nil {
				return Reply{}, nil, err
			}
			ids = append(ids, child.ID)
		}
		if err := q.ownerTransition(ctx, w, actor, e, uuid.Nil); err != nil {
			return Reply{}, nil, err
		}
	}
	_, err = q.db.Exec(ctx, `INSERT INTO board_positions(workspace_id,project_id,ticket_id,position)
 SELECT $1,$2,id,ord FROM unnest($3::uuid[]) WITH ORDINALITY t(id,ord)
 ON CONFLICT(workspace_id,project_id,ticket_id) DO UPDATE SET position=excluded.position`, w, e.Project, ids)
	return Reply{Status: 204, ETag: e.Request.String()}, nil, err
}

type DefectConflict struct {
	Ticket  uuid.UUID
	Reviews []string
}

func (*DefectConflict) Error() string { return "unresolved dependency defects" }

type MoveConflict string

func (m MoveConflict) Error() string { return string(m) }

// Compare the entire tree, including closed tasks, with what the owner saw.
// Lock in stable order and return open descendants deepest first.
func (q *Queries) lockGroup(ctx context.Context, w uuid.UUID, e BoardEdit) ([]BoardEdit, error) {
	rows, err := q.db.Query(ctx, BoardView+`, subtree AS (
 WITH RECURSIVE tree(id,depth) AS (
 SELECT ticket_id,1 FROM board_links WHERE parent_ticket_id=$3
 UNION ALL SELECT l.ticket_id,t.depth+1 FROM board_links l JOIN tree t ON t.id=l.parent_ticket_id
 ) CYCLE id SET cyclic USING path SELECT id,depth,cyclic FROM tree)
 SELECT w.id,w.row_version,w.state,subtree.cyclic FROM subtree JOIN ticket_work w ON w.id=subtree.id
 WHERE w.workspace_id=$1 AND w.project_id=$2 ORDER BY subtree.depth DESC,w.id FOR UPDATE OF w`, w, e.Project, e.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var pending []BoardEdit
	seen := 0
	for rows.Next() {
		child := e
		var state string
		var cycle bool
		if err := rows.Scan(&child.ID, &child.Version, &state, &cycle); err != nil {
			return nil, err
		}
		if cycle || child.ID == e.ID || e.Placement.Descendants[child.ID] != child.Version {
			return nil, pgx.ErrNoRows
		}
		seen++
		if state != "done" && state != "cancelled" {
			pending = append(pending, child)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if seen != len(e.Placement.Descendants) {
		return nil, pgx.ErrNoRows
	}
	return pending, nil
}

// Manual work never creates an agent execution or an acceptance on its behalf.
func (q *Queries) ownerTransition(ctx context.Context, w, actor uuid.UUID, e BoardEdit, root uuid.UUID) error {
	p := e.Placement
	var state, kind, gate string
	var assigned, group, archived, lockedParent, manual, checks bool
	err := q.db.QueryRow(ctx, BoardView+`
 SELECT w.state,coalesce(ed.ticket->>'type',r.record->>'type',c.task_type,'general'),
 coalesce(ed.ticket->>'completion_gate',r.record->>'completion_gate',''),
 w.session_id IS NOT NULL OR EXISTS(SELECT FROM executions x WHERE (x.workspace_id,x.project_id,x.ticket_id)=(w.workspace_id,w.project_id,w.id) AND x.state='active'),
 EXISTS(SELECT FROM board_links WHERE parent_ticket_id=w.id),
 coalesce(ed.ticket->>'board_archive'='true',false) OR coalesce(r.record->>'archived'='true',false),
 EXISTS(WITH RECURSIVE parents(id) AS (
 SELECT parent_ticket_id FROM board_links WHERE ticket_id=w.id UNION
 SELECT l.parent_ticket_id FROM parents a JOIN board_links l ON l.ticket_id=a.id)
 SELECT FROM parents a JOIN ticket_work t ON t.id=a.id AND t.workspace_id=$1 AND t.project_id=$2
 WHERE t.state IN ('done','cancelled') OR EXISTS(SELECT FROM edits WHERE ticket_id=t.id AND ticket->>'board_archive'='true')
 OR EXISTS(SELECT FROM legacy_records WHERE workspace_id=$1 AND collection='tickets' AND source_id=t.id::text AND record->>'archived'='true')),
 EXISTS(SELECT FROM owner_board_moves m WHERE (m.workspace_id,m.project_id,m.ticket_id,m.version,m.state)=(w.workspace_id,w.project_id,w.id,`+BoardStateVersion+`,w.state)),
 EXISTS(SELECT FROM json_array_elements(nullif((coalesce(ed.ticket,r.record)->'definition'->'acceptance')::text,'null')::json))
 OR EXISTS(SELECT FROM manual_reviews m WHERE m.workspace_id=$1 AND m.project_id=$2 AND m.ticket_id=w.id) OR coalesce(r.record->>'manual_acceptance'='true',false)
 FROM ticket_work w LEFT JOIN edits ed ON ed.ticket_id=w.id
 LEFT JOIN legacy_records r ON r.workspace_id=$1 AND r.collection='tickets' AND r.source_id=w.id::text
 LEFT JOIN owner_captures c ON (c.workspace_id,c.project_id,c.id)=(w.workspace_id,w.project_id,w.id)
 WHERE w.workspace_id=$1 AND w.project_id=$2 AND w.id=$3 AND w.row_version=$4`, w, e.Project, e.ID, e.Version).Scan(&state, &kind, &gate, &assigned, &group, &archived, &lockedParent, &manual, &checks)
	if err != nil {
		return err
	}
	note := strings.TrimSpace(p.Note)
	switch {
	case archived:
		return MoveConflict("archived")
	case lockedParent:
		return MoveConflict("parent")
	case assigned:
		return MoveConflict("assigned")
	case group && p.Lane != "done":
		return MoveConflict("group")
	case state == "cancelled":
		return MoveConflict("cancelled")
	case state != "todo" && state != "backlog" && !manual && !(group && state == "in_progress"):
		return MoveConflict("lifecycle")
	case p.Lane == "done" && (gate == "merged" || kind != "general" && !(group && kind == "code" && gate == "work_completed")):
		return MoveConflict("gate")
	case (state == "done" || p.Lane == "done" && checks) && note == "":
		return MoveConflict("note")
	}
	if p.Lane != "todo" {
		reviews, err := q.moveDependencies(ctx, w, e.Project, e.ID)
		if err != nil {
			return err
		}
		confirmed := p.DefectOverrides[e.ID]
		if len(reviews) > 0 {
			if note == "" || !slices.Equal(confirmed, reviews) {
				return &DefectConflict{Ticket: e.ID, Reviews: reviews}
			}
			note = "Owner accepted unresolved dependency defects [" + strings.Join(reviews, ", ") + "] for this move only. " + note
		} else if len(confirmed) > 0 {
			return pgx.ErrNoRows
		}
	}
	if root != uuid.Nil {
		note = strings.TrimSpace("Owner closed via parent " + root.String() + "; no independent verification recorded. " + note)
	} else if group {
		note = strings.TrimSpace("Owner closed group; existing evidence preserved. " + note)
	}
	_, err = q.db.Exec(ctx, `INSERT INTO owner_board_moves(workspace_id,project_id,ticket_id,version,actor_id,previous_state,state,note)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, w, e.Project, e.ID, e.Version+1, actor, state, p.Lane, note)
	if err != nil {
		return err
	}
	_, err = q.db.Exec(ctx, "UPDATE ticket_work SET state=$4,row_version=row_version+1 WHERE workspace_id=$1 AND project_id=$2 AND id=$3", w, e.Project, e.ID, p.Lane)
	return err
}

// Use the same evidence rows as LiveContext. Only an outstanding defect on
// otherwise complete evidence can be acknowledged for an owner move.
func (q *Queries) moveDependencies(ctx context.Context, w, p, id uuid.UUID) ([]string, error) {
	var missing bool
	var reviews []string
	err := q.db.QueryRow(ctx, BoardView+`, cards AS (
 SELECT 0 AS depth,coalesce(ed.ticket,r.record) AS t
 FROM ticket_work w LEFT JOIN edits ed ON ed.ticket_id=w.id
 LEFT JOIN legacy_records r ON r.workspace_id=w.workspace_id AND r.collection='tickets'
 AND r.source_id=w.id::text AND r.record->>'project_id'=w.project_id::text
 WHERE w.workspace_id=$1 AND w.project_id=$2 AND w.id=$3
 ), evidence_rows AS (`+dependencyEvidence+`)
 SELECT EXISTS(SELECT FROM evidence_rows WHERE state IS DISTINCT FROM 'done' OR evidence IS NULL),
 ARRAY(SELECT ticket_id||':'||defect::text FROM evidence_rows WHERE defect IS NOT NULL ORDER BY ticket_id)`, w, p, id).Scan(&missing, &reviews)
	if err != nil {
		return nil, err
	}
	if missing {
		return nil, MoveConflict("dependencies")
	}
	return reviews, nil
}
