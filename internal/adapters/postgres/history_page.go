package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"github.com/zxy920319/WuMode-Hub/internal/remote"
)

var ErrHistoryPage = errors.New("invalid history page")

// HistoryPage limits the indexed scan before encoding, independently of BoardView.
func (q *Queries) HistoryPage(ctx context.Context, w uuid.UUID, in remote.Request) (json.RawMessage, error) {
	var raw json.RawMessage
	if in.HistoryPage == "sessions" {
		if in.Object != uuid.Nil || in.BeforeRevision != 0 || in.ExactRevision != 0 {
			return nil, ErrHistoryPage
		}
		var after uuid.UUID
		if in.AfterSession != nil {
			after = *in.AfterSession
		}
		err := q.db.QueryRow(ctx, `WITH items AS (SELECT id,ended_at FROM collaboration_sessions
 WHERE workspace_id=$1 AND project_id=$2 AND id >= $3 AND ($4 OR id > $3)
 ORDER BY id LIMIT 101), page AS (SELECT * FROM items ORDER BY id LIMIT 100)
 SELECT json_build_object('sessions',coalesce(json_agg(page ORDER BY id),'[]'),
 'next_after_session',CASE WHEN (SELECT count(*) FROM items)>100 THEN (SELECT id FROM page ORDER BY id DESC LIMIT 1) END) FROM page`, w, in.Project, after, in.AfterSession == nil).Scan(&raw)
		return raw, err
	}
	if in.Object == uuid.Nil || in.AfterSession != nil || in.BeforeRevision < 0 || in.ExactRevision < 0 || in.ExactRevision != 0 && in.BeforeRevision != 0 {
		return nil, ErrHistoryPage
	}
	columns, limit := "revision,title,body_sha256,published_at", 50
	switch in.HistoryPage {
	case "index":
	case "revisions":
		columns, limit = "*", 2
	default:
		return nil, ErrHistoryPage
	}
	// Published revisions are immutable. Later publications cannot move the cursor.
	predicate := ""
	args := []any{w, in.Project, in.Object, limit}
	if in.ExactRevision > 0 {
		predicate = " AND revision=$5"
		args = append(args, in.ExactRevision)
	} else if in.BeforeRevision > 0 {
		predicate = " AND revision<$5"
		args = append(args, in.BeforeRevision)
	}
	err := q.db.QueryRow(ctx, `WITH items AS (SELECT `+columns+` FROM document_revisions
 WHERE workspace_id=$1 AND project_id=$2 AND document_id=$3`+predicate+`
 ORDER BY revision DESC LIMIT ($4::int+1)), page AS (SELECT * FROM items ORDER BY revision DESC LIMIT $4)
 SELECT json_build_object('revisions',coalesce(json_agg(page ORDER BY revision DESC),'[]'),
 'next_before_revision',CASE WHEN (SELECT count(*) FROM items)>$4 THEN min(revision) END) FROM page`, args...).Scan(&raw)
	return raw, err
}
