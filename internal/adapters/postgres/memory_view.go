package postgres

import (
	"context"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/zxy920319/WuMode-Hub/internal/compat"
	"github.com/zxy920319/WuMode-Hub/internal/core/knowledge"
)

// MemoryView never contains unapproved body text. Build it anew for each
// authenticated request and use only the selected snapshot for expansion.
type MemoryView struct {
	Workspace, Snapshot uuid.UUID
	Commit              string
	Project             knowledge.Project
	Documents           map[string]knowledge.Document
}

func (m MemoryIndex) View(ctx context.Context, who MemoryIdentity, shared bool) (*MemoryView, error) {
	active, err := m.Active(ctx)
	if err != nil {
		return nil, err
	}
	w, s := m.Workspace, active.ID
	r := knowledge.Registry{Projects: map[string]knowledge.Project{}, Spaces: map[string]knowledge.Space{}}
	rows, err := m.Pool.Query(ctx, "SELECT registry FROM memory_projects WHERE workspace_id=$1 AND snapshot_id=$2", w, s)
	if err != nil {
		return nil, err
	}
	projects, err := pgx.CollectRows(rows, pgx.RowTo[knowledge.Project])
	if err != nil {
		return nil, err
	}
	for _, p := range projects {
		r.Projects[p.ID] = p
		for _, space := range p.Spaces {
			r.Spaces[space] = knowledge.Space{ID: space}
		}
	}
	project, ok := r.Projects[who.Project.String()]
	if !ok {
		return nil, pgx.ErrNoRows
	}
	var repository string
	err = m.Pool.QueryRow(ctx, `SELECT coalesce(b.github_id::text,'') FROM effective_repositories e
 LEFT JOIN repository_bindings b ON (b.workspace_id,b.project_id,b.revision)=(e.workspace_id,e.project_id,e.binding_revision)
 WHERE e.workspace_id=$1 AND e.project_id=$2`, w, who.Project).Scan(&repository)
	if err != nil {
		return nil, err
	}
	// A single included Space document also needs current Memory consent for
	// an actual member project on this enrolled device. This is only an
	// additional origin check, never a union of project grants or memberships.
	permitted := map[string]bool{}
	for _, space := range project.Spaces {
		permitted[space] = true
	}
	if shared && len(project.Includes) > 0 {
		members := make([]uuid.UUID, 0, len(projects))
		for _, member := range projects {
			if member.ID == project.ID || len(member.Spaces) == 0 {
				continue
			}
			id, e := uuid.Parse(member.ID)
			if e != nil {
				return nil, e
			}
			members = append(members, id)
		}
		if len(members) > 0 {
			rows, err := m.Pool.Query(ctx, "SELECT c.project_id"+consentForDevice+" AND c.memory_hash IS NOT NULL AND c.project_id=ANY($3::uuid[])", w, who.Device, members)
			if err != nil {
				return nil, err
			}
			granted, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
			if err != nil {
				return nil, err
			}
			for _, id := range granted {
				for _, space := range r.Projects[id.String()].Spaces {
					permitted[space] = true
				}
			}
		}
	}
	// A project token never unlocks a sibling's private records. Unconfirmed
	// component scopes are denied until Hub can resolve their identity.
	access := knowledge.Access{ProjectID: project.ID, Shared: shared, Permit: func(d knowledge.Document) bool {
		switch d.Scope {
		case "global":
			return true
		case "space":
			return permitted[d.SpaceID]
		case "project":
			return d.ProjectID == project.ID
		case "repository":
			return d.ProjectID == project.ID && repository != "" && repository == d.RepositoryID
		}
		return false
	}}
	rows, err = m.Pool.Query(ctx, `SELECT document_id,kind,scope,coalesce(project_id::text,''),coalesce(space_id,''),coalesce(repository_id,''),coalesce(component_id,''),title,path
 FROM memory_documents WHERE workspace_id=$1 AND snapshot_id=$2 AND (project_id=$3 OR scope IN ('space','global'))`, w, s, who.Project)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	v := &MemoryView{Workspace: w, Snapshot: s, Commit: active.CommitSha, Project: project, Documents: map[string]knowledge.Document{}}
	for rows.Next() {
		var d knowledge.Document
		if err = rows.Scan(&d.ID, &d.Type, &d.Scope, &d.ProjectID, &d.SpaceID, &d.RepositoryID, &d.ComponentID, &d.Title, &d.Path); err != nil {
			return nil, err
		}
		if r.Visible(access, d) {
			v.Documents[d.ID] = d
		}
	}
	if rows.Err() != nil {
		return nil, rows.Err()
	}
	return v, nil
}

func (q *Queries) MemoryDocument(ctx context.Context, v *MemoryView, id string) (knowledge.Document, error) {
	actual := id
	d, ok := v.Documents[actual]
	if !ok {
		switch id {
		case compat.CharterDocument:
			actual = compat.LegacyCharterDocument
		case compat.LegacyCharterDocument:
			actual = compat.CharterDocument
		default:
			return knowledge.Document{}, pgx.ErrNoRows
		}
		d, ok = v.Documents[actual]
		if !ok {
			return knowledge.Document{}, pgx.ErrNoRows
		}
	}
	err := q.db.QueryRow(ctx, "SELECT markdown FROM memory_documents WHERE workspace_id=$1 AND snapshot_id=$2 AND document_id=$3", v.Workspace, v.Snapshot, actual).Scan(&d.Markdown)
	if err != nil {
		return knowledge.Document{}, err
	}
	if id == compat.LegacyCharterDocument {
		// Installed clients validate both the old document ID and old Space ID.
		// Present the same immutable document under the requested alias even
		// when migration already canonicalized its stored Space ID.
		d.ID = id
		d.SpaceID = compat.LegacyCharterSpace
	} else if id == compat.CharterDocument && id != actual {
		d.ID = id
		d.SpaceID = compat.CharterSpace
	}
	return d, nil
}
func (q *Queries) MemoryChunk(ctx context.Context, v *MemoryView, id string) (knowledge.Chunk, error) {
	var c knowledge.Chunk
	err := q.db.QueryRow(ctx, "SELECT document_id FROM memory_chunks WHERE workspace_id=$1 AND snapshot_id=$2 AND chunk_id=$3", v.Workspace, v.Snapshot, id).Scan(&c.DocumentID)
	if err != nil {
		return c, err
	}
	if _, ok := v.Documents[c.DocumentID]; !ok {
		return knowledge.Chunk{}, pgx.ErrNoRows
	}
	c.ID = id
	err = q.db.QueryRow(ctx, `SELECT heading_path,start_line,end_line,body FROM memory_chunks
 WHERE workspace_id=$1 AND snapshot_id=$2 AND chunk_id=$3 AND document_id=$4`, v.Workspace, v.Snapshot, id, c.DocumentID).Scan(&c.HeadingPath, &c.StartLine, &c.EndLine, &c.Text)
	return c, err
}
