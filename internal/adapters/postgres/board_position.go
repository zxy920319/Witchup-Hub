package postgres

import (
	"context"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"slices"
)

type Placement struct {
	Anchor   uuid.UUID
	After    bool
	Expected []uuid.UUID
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
