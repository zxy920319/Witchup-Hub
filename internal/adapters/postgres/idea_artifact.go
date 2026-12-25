package postgres

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/zxy920319/WuMode-Hub/internal/filestore"
	"github.com/zxy920319/WuMode-Hub/internal/remote"
	"slices"
	"strings"
)

type ArtifactFile struct {
	ID      uuid.UUID `json:"file_id"`
	Version uuid.UUID `json:"version_id"`
}
type Artifact struct {
	ID          uuid.UUID     `json:"artifact_id"`
	Revision    int64         `json:"revision"`
	Idea        uuid.UUID     `json:"idea_id"`
	Content     int64         `json:"content_version"`
	Ticket      *uuid.UUID    `json:"ticket_id,omitempty"`
	Trace       *uuid.UUID    `json:"trace_id,omitempty"`
	Kind        string        `json:"type"`
	Description string        `json:"description"`
	Source      *ArtifactFile `json:"source,omitempty"`
	Preview     *ArtifactFile `json:"preview,omitempty"`
	Config      *ArtifactFile `json:"config,omitempty"`
	Missing     string        `json:"missing,omitempty"`
}

func (q *Queries) recordArtifact(ctx context.Context, c Command, in remote.Request) (Reply, []Message, error) {
	var a Artifact
	fail := func(e error) (Reply, []Message, error) { return Reply{}, nil, e }
	dec := json.NewDecoder(strings.NewReader(string(in.Task)))
	dec.DisallowUnknownFields()
	if dec.Decode(&a) != nil || a.ID != uuid.Nil || a.Revision != 0 || a.Idea == uuid.Nil || a.Content < 1 || in.Version < 0 || strings.TrimSpace(a.Description) == "" || len(a.Description) > 1024 || len(a.Missing) > 256 || a.Source == nil && strings.TrimSpace(a.Missing) == "" || sensitiveExcerpt.MatchString(a.Description+" "+a.Missing) || strings.Contains(a.Description+a.Missing, "://") {
		return fail(ErrInvalidCommand)
	}
	switch a.Kind {
	case "markdown", "table", "formula", "code", "image", "mermaid", "svg", "chart", "prototype", "preview":
	default:
		return fail(ErrInvalidCommand)
	}
	if a.Kind == "preview" && a.Source != nil {
		return fail(ErrInvalidCommand)
	}
	w, p := c.WorkspaceID, c.ProjectID
	a.ID = in.Object
	a.Revision = in.Version + 1
	var ok bool
	if err := q.db.QueryRow(ctx, `SELECT true FROM idea_events WHERE workspace_id=$1 AND idea_id=$2 AND version=$3`, w, a.Idea, a.Content).Scan(&ok); err != nil {
		return fail(err)
	}
	if a.Trace != nil {
		if err := q.db.QueryRow(ctx, `SELECT true FROM idea_provenance WHERE workspace_id=$1 AND project_id=$2 AND id=$3 AND idea_id=$4 AND removed_at IS NULL AND ($5::uuid IS NULL OR ticket_id=$5) FOR SHARE`, w, p, a.Trace, a.Idea, a.Ticket).Scan(&ok); err != nil {
			return fail(err)
		}
	}
	if a.Ticket != nil {
		if err := q.db.QueryRow(ctx, `SELECT true FROM ticket_work WHERE workspace_id=$1 AND project_id=$2 AND id=$3`, w, p, a.Ticket).Scan(&ok); err != nil {
			return fail(err)
		}
	}
	if in.Version > 0 {
		if err := q.db.QueryRow(ctx, `SELECT true FROM idea_artifacts WHERE workspace_id=$1 AND project_id=$2 AND id=$3 AND revision=$4 AND idea_id=$5 AND content_version<=$6`, w, p, a.ID, in.Version, a.Idea, a.Content).Scan(&ok); err != nil {
			return fail(err)
		}
	}
	for _, ref := range []*ArtifactFile{a.Source, a.Preview, a.Config} {
		if ref == nil {
			continue
		}
		tag, err := q.db.Exec(ctx, `INSERT INTO file_refs(workspace_id,project_id,file_id,version_id,kind,target)
 SELECT $1,$2,f.id,v.id,'idea',$5 FROM project_files f JOIN file_versions v ON(v.workspace_id,v.project_id,v.file_id)=(f.workspace_id,f.project_id,f.id)
 WHERE f.workspace_id=$1 AND f.project_id=$2 AND f.id=$3 AND v.id=$4 AND f.deleted_at IS NULL
 ON CONFLICT(workspace_id,project_id,file_id,version_id,kind,target) DO UPDATE SET target=excluded.target`, w, p, ref.ID, ref.Version, a.ID)
		if err != nil {
			return fail(err)
		}
		if tag.RowsAffected() != 1 {
			return fail(pgx.ErrNoRows)
		}
	}
	raw, _ := json.Marshal(a)
	tag, e := q.db.Exec(ctx, `INSERT INTO idea_artifacts(workspace_id,project_id,id,revision,idea_id,content_version,trace_id,ticket_id,metadata) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) ON CONFLICT DO NOTHING`, w, p, a.ID, a.Revision, a.Idea, a.Content, a.Trace, a.Ticket, raw)
	if e != nil {
		return fail(e)
	}
	if tag.RowsAffected() != 1 {
		return fail(pgx.ErrNoRows)
	}
	var sid uuid.UUID
	if c.SessionID != nil {
		sid = *c.SessionID
	}
	receipt, _ := json.Marshal(map[string]any{"artifact_id": a.ID, "revision": a.Revision})
	body, e := json.Marshal(remote.Response{Session: sid, State: in.Kind, Version: a.Revision, Context: receipt})
	return Reply{Status: 200, Body: body}, nil, e
}
func (q *Queries) Artifacts(ctx context.Context, w uuid.UUID, in remote.Request) (json.RawMessage, error) {
	var f struct {
		Idea    uuid.UUID `json:"idea_id"`
		Ticket  uuid.UUID `json:"ticket_id"`
		Content int64     `json:"content_version"`
		Query   string    `json:"query"`
		History bool      `json:"history"`
	}
	if len(in.Task) > 0 && json.Unmarshal(in.Task, &f) != nil || in.Offset < 0 || len(f.Query) > 512 {
		return nil, ErrInvalidCommand
	}
	var data json.RawMessage
	err := q.db.QueryRow(ctx, `WITH selected AS (
 SELECT a.*,row_number() OVER(PARTITION BY a.id ORDER BY revision DESC) n FROM idea_artifacts a
 WHERE a.workspace_id=$1 AND a.project_id=$2 AND ($3::uuid IS NULL OR a.id=$3) AND ($4::uuid IS NULL OR idea_id=$4) AND ($5::uuid IS NULL OR ticket_id=$5)
 AND ($6::bigint=0 OR content_version=$6) AND ($7::bigint=0 OR revision=$7)
 ), page AS (
 SELECT metadata FROM selected a WHERE (n=1 OR $8)
 AND strpos(lower(metadata->>'description'),lower($9))>0
 AND (trace_id IS NULL OR EXISTS(SELECT FROM idea_provenance t WHERE t.workspace_id=$1 AND t.project_id=$2 AND t.id=a.trace_id AND t.removed_at IS NULL))
 AND NOT EXISTS(SELECT FROM jsonb_each(metadata) item WHERE item.key IN ('source','preview','config') AND NOT EXISTS(
 SELECT FROM project_files f JOIN file_versions v ON(v.workspace_id,v.project_id,v.file_id)=(f.workspace_id,f.project_id,f.id)
 WHERE f.workspace_id=$1 AND f.project_id=$2 AND f.id=(item.value->>'file_id')::uuid AND v.id=(item.value->>'version_id')::uuid AND f.deleted_at IS NULL))
 ORDER BY created_at DESC,id,revision DESC LIMIT 25 OFFSET $10
 ) SELECT coalesce(jsonb_agg(metadata),'[]') FROM page`, w, in.Project, nullableFileID(in.Object), nullableFileID(f.Idea), nullableFileID(f.Ticket), f.Content, in.ExactRevision, f.History, f.Query, in.Offset).Scan(&data)
	return data, err
}

func (q *Queries) MemoryArtifacts(ctx context.Context, v *MemoryView, who MemoryIdentity, terms []string, limit int) ([]map[string]any, error) {
	var allowed bool
	err := q.db.QueryRow(ctx, "SELECT EXISTS(SELECT 1"+liveConsent+" AND g.id=$4 AND $5=ANY(g.scopes) AND c.memory_hash IS NOT NULL)", v.Workspace, who.Device, who.Project, who.Grant, "read").Scan(&allowed)
	hits := []map[string]any{}
	if err != nil || !allowed {
		return hits, err
	}
	seen := map[uuid.UUID]bool{}
	for _, term := range terms {
		filter, _ := json.Marshal(map[string]string{"query": term})
		for offset := 0; len(hits) < limit; offset += 25 {
			raw, e := q.Artifacts(ctx, v.Workspace, remote.Request{Project: who.Project, Task: filter, Offset: offset})
			if e != nil {
				return nil, e
			}
			var items []Artifact
			if e = json.Unmarshal(raw, &items); e != nil {
				return nil, e
			}
			for _, a := range items {
				if seen[a.ID] {
					continue
				}
				view, e := q.Content(v.Workspace).Current(ctx, a.Idea)
				if e != nil {
					return nil, e
				}
				if view.Status == "Archived" || slices.Contains(view.Tags, "memory:off") {
					continue
				}
				seen[a.ID] = true
				hits = append(hits, map[string]any{"idea_id": a.Idea, "content_version": a.Content, "artifact_id": a.ID, "revision": a.Revision, "type": a.Kind, "description": a.Description, "reason": term})
				if len(hits) >= limit {
					return hits, nil
				}
			}
			if len(items) < 25 {
				break
			}
		}
	}
	return hits, nil
}
func (q *Queries) deriveArtifact(ctx context.Context, s filestore.Backend, c Command, in remote.Request) (Reply, []Message, error) {
	var edit struct {
		Data    []byte    `json:"data"`
		Version uuid.UUID `json:"version_id"`
	}
	if json.Unmarshal(in.Task, &edit) != nil || edit.Data == nil || edit.Version == uuid.Nil || in.Version < 1 {
		return Reply{}, nil, ErrInvalidCommand
	}
	raw, e := q.Artifacts(ctx, c.WorkspaceID, remote.Request{Project: c.ProjectID, Object: in.Object})
	if e != nil {
		return Reply{}, nil, e
	}
	var items []Artifact
	if json.Unmarshal(raw, &items) != nil || len(items) != 1 || items[0].Revision != in.Version || items[0].Source == nil {
		return Reply{}, nil, pgx.ErrNoRows
	}
	a := items[0]
	var name string
	if e = q.db.QueryRow(ctx, "SELECT name FROM file_versions WHERE workspace_id=$1 AND project_id=$2 AND file_id=$3 AND id=$4", c.WorkspaceID, c.ProjectID, a.Source.ID, a.Source.Version).Scan(&name); e != nil {
		return Reply{}, nil, e
	}
	upload, _ := json.Marshal(FileInput{Name: name, Data: edit.Data, Base: a.Source.Version, Version: edit.Version})
	if _, _, e = q.ChangeFile(ctx, s, c, remote.Request{Kind: "put", Object: a.Source.ID, Task: upload}); e != nil {
		return Reply{}, nil, e
	}
	a.ID = uuid.Nil
	a.Revision = 0
	a.Source.Version = edit.Version
	a.Preview = nil
	a.Missing = "preview not regenerated"
	in.Task, _ = json.Marshal(a)
	return q.recordArtifact(ctx, c, in)
}
