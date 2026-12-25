package postgres

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/zxy920319/WuMode-Hub/internal/remote"
)

func (q *Queries) IdeaDetails(ctx context.Context, w uuid.UUID, in remote.Request) (json.RawMessage, int64, error) {
	store := q.Content(w)
	v, err := store.Current(ctx, in.Object)
	if err != nil {
		return nil, 0, err
	}
	var value any = v
	switch in.Kind {
	case "idea_portable":
		return q.portableIdea(ctx, w, in.Project, v)
	case "idea_export":
		if in.ExactRevision > 0 {
			if v, err = store.Revision(ctx, v.ID, in.ExactRevision); err != nil {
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
		rev, e := store.Revision(ctx, v.ID, in.ExactRevision)
		if e != nil {
			return nil, 0, e
		}
		data, e := json.Marshal(rev)
		return data, rev.Version, e
	case "idea_history":
		data, e := store.History(ctx, v.ID, v.Version, in.BeforeRevision)
		return data, v.Version, e
	}
	data, err := json.Marshal(value)
	return data, v.Version, err
}
