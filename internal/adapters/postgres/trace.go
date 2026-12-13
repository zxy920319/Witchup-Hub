package postgres

import (
	"context"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/zxy920319/witchup/internal/core/evidence"
)

type TraceTicket struct {
	ID    uuid.UUID
	Label string
}
type TraceStep struct{ Snapshot, Execution, Digest string }
type Trace struct {
	Missing      []string
	LegacyStatus string
	Ticket       uuid.UUID
	Steps        []TraceStep
	Observations []evidence.Entry
	Legacy       []evidence.Legacy
}

func (q *Queries) TraceTickets(ctx context.Context, w, p uuid.UUID) ([]TraceTicket, error) {
	rows, err := q.db.Query(ctx, `SELECT t.id,coalesce(nullif(left(c.title,150),''),t.id::text)
 FROM ticket_work t LEFT JOIN LATERAL (
 SELECT replace(canonical_json,E'\\u0000',E'\\u0001')::json #>> '{ticket,title}' AS title
 FROM context_snapshots WHERE workspace_id=t.workspace_id AND project_id=t.project_id AND ticket_id=t.id ORDER BY created_at DESC,id DESC LIMIT 1
 ) c ON true WHERE t.workspace_id=$1 AND t.project_id=$2 ORDER BY 2,t.id`, w, p)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[TraceTicket])
}
func (q *Queries) Trace(ctx context.Context, w, p, t uuid.UUID) (Trace, error) {
	var trace Trace
	if err := q.db.QueryRow(ctx, "SELECT id FROM ticket_work WHERE workspace_id=$1 AND project_id=$2 AND id=$3", w, p, t).Scan(&trace.Ticket); err != nil {
		return Trace{}, err
	}
	rows, err := q.db.Query(ctx, `SELECT c.id::text,coalesce(x.id::text,''),c.digest FROM context_snapshots c
 LEFT JOIN executions x ON x.workspace_id=c.workspace_id AND x.project_id=c.project_id AND x.ticket_id=c.ticket_id AND x.snapshot_id=c.id
 WHERE c.workspace_id=$1 AND c.project_id=$2 AND c.ticket_id=$3 ORDER BY c.created_at DESC,x.started_at DESC,c.id`, w, p, t)
	if err != nil {
		return Trace{}, err
	}
	trace.Steps, err = pgx.CollectRows(rows, pgx.RowToStructByPos[TraceStep])
	if err != nil {
		return Trace{}, err
	}
	trace.Observations, err = q.Evidence(ctx, w, p, t)
	if err != nil {
		return Trace{}, err
	}
	// Project only hashes and references, never raw imported records.
	rows, err = q.db.Query(ctx, `SELECT collection,ordinal,coalesce(source_id,''),sha256 FROM legacy_records
 WHERE workspace_id=$1 AND record->>'project_id'=$2 AND record->>'ticket_id'=$3
 ORDER BY collection,ordinal`, w, p.String(), t.String())
	if err != nil {
		return Trace{}, err
	}
	for _, d := range []evidence.Dimension{evidence.Integration, evidence.Checks, evidence.Acceptance, evidence.Deployment, evidence.Runtime} {
		found := false
		for _, entry := range trace.Observations {
			if entry.Observation.Dimension == d {
				found = true
				break
			}
		}
		if !found {
			trace.Missing = append(trace.Missing, string(d))
		}
	}
	trace.Legacy, err = pgx.CollectRows(rows, pgx.RowToStructByPos[evidence.Legacy])
	if len(trace.Legacy) > 0 {
		trace.LegacyStatus = "legacy_unverified"
	}
	return trace, err
}
