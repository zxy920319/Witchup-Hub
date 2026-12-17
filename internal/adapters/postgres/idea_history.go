package postgres

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/zxy920319/witchup/internal/remote"
)

func (q *Queries) IdeaDetails(ctx context.Context, w uuid.UUID, in remote.Request) (json.RawMessage, int64, error) {
	v, err := q.ReadIdea(ctx, w, in.Object)
	if err != nil {
		return nil, 0, err
	}
	var value any = v
	switch in.Kind {
	case "idea_export":
		if in.ExactRevision > 0 {
			if err = q.db.QueryRow(ctx, "SELECT snapshot FROM idea_events WHERE workspace_id=$1 AND idea_id=$2 AND version=$3", w, v.ID, in.ExactRevision).Scan(&v); err != nil {
				return nil, 0, err
			}
		}
		return q.IdeaMarkdown(ctx, w, in.Project, v)
	case "idea_links":
		data, e := q.IdeaLinks(ctx, w, in.Project, v.ID)
		return data, v.Version, e
	case "idea_brief":
		brief := v.Context.Brief()
		brief["id"], brief["version"], brief["title"], brief["summary"] = v.ID, v.Version, v.Title, v.Summary
		if brief["origin"].([]string)[0] == "未知" {
			brief["origin"] = []string{v.Original}
		}
		value = brief
	case "idea_version":
		var data json.RawMessage
		err = q.db.QueryRow(ctx, "SELECT snapshot FROM idea_events WHERE workspace_id=$1 AND idea_id=$2 AND version=$3", w, v.ID, in.ExactRevision).Scan(&data)
		return data, in.ExactRevision, err
	case "idea_history":
		var data json.RawMessage
		err = q.db.QueryRow(ctx, `SELECT coalesce(jsonb_agg(e ORDER BY version DESC),'[]') FROM (
 SELECT id,version,kind,actor_id,session_id,recorded_at,
 coalesce(snapshot->'last_note'->'occurred',to_jsonb(recorded_at)) occurred,
 coalesce(snapshot->'last_note'->>'attribution',actor_id::text) attribution,
 snapshot->'last_note' note FROM idea_events
 WHERE workspace_id=$1 AND idea_id=$2 AND version<=$3 AND ($4::bigint=0 OR version<$4)
 ORDER BY version DESC LIMIT 25) e`, w, v.ID, v.Version, in.BeforeRevision).Scan(&data)
		return data, v.Version, err
	}
	data, err := json.Marshal(value)
	return data, v.Version, err
}
