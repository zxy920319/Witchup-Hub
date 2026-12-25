package postgres

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/zxy920319/WuMode-Hub/internal/core/idea"
	"strings"
)

type IdeaFilter struct {
	Query, Tag string
	Project    *uuid.UUID
	Status     idea.Status
	Limit      int
	Oldest     bool
}

func (q *Queries) SearchIdeas(ctx context.Context, w uuid.UUID, raw json.RawMessage, offset int) (json.RawMessage, error) {
	var f IdeaFilter
	if len(raw) > 0 {
		dec := json.NewDecoder(strings.NewReader(string(raw)))
		dec.DisallowUnknownFields()
		if dec.Decode(&f) != nil {
			return nil, ErrInvalidCommand
		}
	}
	if f.Limit == 0 {
		f.Limit = 25
	}
	if f.Limit < 1 || f.Limit > 100 || offset < 0 || len(f.Query) > 1024 || f.Status != "" && new(idea.Record).SetStatus(f.Status) != nil {
		return nil, ErrInvalidCommand
	}
	var result json.RawMessage
	err := q.db.QueryRow(ctx, `WITH matches AS MATERIALIZED (
 SELECT i.id,i.version,i.updated_at,(data->>'pinned')::boolean pinned,
 data->>'title' title,data->>'summary' summary,data->>'status' status,data->'tags' tags
 FROM ideas i WHERE workspace_id=$1
 AND (CASE WHEN $2='' THEN data->>'status'<>'Archived' ELSE data->>'status'=$2 END)
 AND ($3='' OR data->'tags' ? $3)
 AND ($4::uuid IS NULL OR EXISTS (SELECT FROM idea_links l WHERE l.workspace_id=i.workspace_id AND l.src=i.id AND l.kind='project' AND l.target=$4 AND l.until_version IS NULL))
 AND ($5='' OR (idea_pairs(idea_text(data)) @> idea_pairs(lower($5)) AND strpos(idea_text(data),lower($5))>0))
 ), page AS (
 SELECT m.*,ARRAY(SELECT target FROM idea_links WHERE workspace_id=$1 AND src=m.id AND kind='project' AND until_version IS NULL ORDER BY target) projects
 FROM matches m ORDER BY pinned DESC,CASE WHEN $8::boolean THEN updated_at END ASC,updated_at DESC,id LIMIT $6 OFFSET $7
 )
 SELECT jsonb_build_object('total',(SELECT count(*) FROM matches),'items',
 coalesce(jsonb_agg(page ORDER BY pinned DESC,CASE WHEN $8::boolean THEN updated_at END ASC,updated_at DESC,id),'[]'))
 FROM page`, w, f.Status, f.Tag, f.Project, strings.TrimSpace(f.Query), f.Limit, offset, f.Oldest).Scan(&result)
	return result, err
}
