package postgres

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/zxy920319/WuMode-Hub/internal/filestore"
	"github.com/zxy920319/WuMode-Hub/internal/remote"
	"net/http"
	"path/filepath"
	"strings"
)

type FileInput struct {
	Name    string    `json:"name"`
	Data    []byte    `json:"data"`
	SHA     string    `json:"sha256"`
	Version uuid.UUID `json:"version_id"`
	Base    uuid.UUID `json:"base_version"`
	Kind    string    `json:"kind"`
	Target  uuid.UUID `json:"target"`
	Deleted bool      `json:"deleted"`
}

func (q *Queries) ReadFiles(ctx context.Context, s filestore.Backend, w uuid.UUID, in remote.Request) (json.RawMessage, error) {
	var f FileInput
	if len(in.Task) > 0 && json.Unmarshal(in.Task, &f) != nil || in.Offset < 0 {
		return nil, ErrInvalidCommand
	}
	p, id := in.Project, in.Object
	if err := q.ActiveIdeaProject(ctx, w, p); err != nil {
		return nil, err
	}
	if in.Kind == "artifacts" {
		return q.Artifacts(ctx, w, in)
	}
	if in.Kind == "get" {
		var hash, name, mime string
		if err := q.db.QueryRow(ctx, `SELECT v.sha256,v.name,v.mime FROM file_versions v JOIN project_files f ON (f.workspace_id,f.project_id,f.id)=(v.workspace_id,v.project_id,v.file_id) WHERE f.workspace_id=$1 AND f.project_id=$2 AND f.id=$3 AND v.id=$4 AND f.deleted_at IS NULL`, w, p, id, f.Version).Scan(&hash, &name, &mime); err != nil {
			return nil, err
		}
		data, e := s.Get(filestore.Key{Project: p, File: id, Version: f.Version}, hash)
		if e != nil {
			return nil, e
		}
		return json.Marshal(map[string]any{"name": name, "mime": mime, "sha256": hash, "data": data, "file_id": id, "version_id": f.Version})
	}
	if in.Kind != "list" {
		return nil, ErrInvalidCommand
	}
	var result json.RawMessage
	err := q.db.QueryRow(ctx, `SELECT coalesce(jsonb_agg(x),'[]') FROM (
 SELECT v.file_id,v.id version_id,v.name,v.mime,v.bytes,v.sha256,v.actor_id,v.created_at,v.state,f.current_version,f.deleted_at,
 (SELECT coalesce(jsonb_agg(jsonb_build_object('target',r.target,'kind',r.kind,'cover',r.cover)),'[]') FROM file_refs r WHERE (r.workspace_id,r.project_id,r.file_id,r.version_id)=(v.workspace_id,v.project_id,v.file_id,v.id)) refs
 FROM file_versions v JOIN project_files f ON (f.workspace_id,f.project_id,f.id)=(v.workspace_id,v.project_id,v.file_id)
 WHERE f.workspace_id=$1 AND f.project_id=$2 AND (f.deleted_at IS NOT NULL)=$3 AND (f.archived_at IS NULL OR $3 OR $4::uuid IS NOT NULL OR $5::uuid IS NOT NULL) AND ($4::uuid IS NULL OR f.id=$4)
 AND ($5::uuid IS NULL OR EXISTS(SELECT FROM file_refs r WHERE (r.workspace_id,r.project_id,r.file_id,r.version_id)=(v.workspace_id,v.project_id,v.file_id,v.id) AND r.target=$5 AND ($6='' OR r.kind=$6)))
 AND strpos(lower(v.name),lower($7))>0 ORDER BY v.created_at DESC,v.id LIMIT 50 OFFSET $8
 ) x`, w, p, f.Deleted, nullableFileID(id), nullableFileID(f.Target), f.Kind, f.Name, in.Offset).Scan(&result)
	return result, err
}
func nullableFileID(id uuid.UUID) any {
	if id == uuid.Nil {
		return nil
	}
	return id
}
func (q *Queries) ChangeFile(ctx context.Context, s filestore.Backend, c Command, in remote.Request) (Reply, []Message, error) {
	fail := func(e error) (Reply, []Message, error) { return Reply{}, nil, e }
	w, p, id := c.WorkspaceID, c.ProjectID, in.Object
	var f FileInput
	if id == uuid.Nil || c.Key == uuid.Nil || json.Unmarshal(in.Task, &f) != nil {
		return fail(ErrInvalidCommand)
	}
	var ok bool
	if err := q.db.QueryRow(ctx, "SELECT true FROM projects WHERE workspace_id=$1 AND id=$2 AND NOT archived FOR UPDATE", w, p).Scan(&ok); err != nil {
		return fail(err)
	}
	if in.Kind == "derive" {
		return q.deriveArtifact(ctx, s, c, in)
	}
	if in.Kind == "artifact" {
		return q.recordArtifact(ctx, c, in)
	}
	if in.Kind == "put" && f.Base == uuid.Nil {
		tag, err := q.db.Exec(ctx, "INSERT INTO project_files(workspace_id,project_id,id,current_version) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING", w, p, id, f.Version)
		if err != nil {
			return fail(err)
		}
		if tag.RowsAffected() != 1 {
			return fail(pgx.ErrNoRows)
		}
	} else {
		var current uuid.UUID
		if err := q.db.QueryRow(ctx, "SELECT current_version FROM project_files WHERE workspace_id=$1 AND project_id=$2 AND id=$3 AND (deleted_at IS NOT NULL)=$4 FOR UPDATE", w, p, id, in.Kind == "restore").Scan(&current); err != nil {
			return fail(err)
		}
		if in.Kind == "put" && current != f.Base {
			return fail(pgx.ErrNoRows)
		}
	}
	switch in.Kind {
	case "put":
		if f.Version == uuid.Nil || f.Data == nil || len(f.Data) > filestore.Limit || len(f.Name) > 255 || !filepath.IsLocal(f.Name) || strings.ContainsAny(f.Name, "/\\:\x00\r\n") || strings.TrimSpace(f.Name) == "" || f.Name == "." || f.Name == ".." {
			return fail(ErrInvalidCommand)
		}
		mime := http.DetectContentType(f.Data)
		hash := filestore.Digest(f.Data)
		if f.SHA != "" && f.SHA != hash {
			return fail(ErrInvalidCommand)
		}
		// Insert inside the uncommitted transaction. No reader sees a ready row until Put succeeds.
		tag, err := q.db.Exec(ctx, `INSERT INTO file_versions(workspace_id,project_id,file_id,id,name,mime,bytes,sha256,actor_id,state) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,'ready') ON CONFLICT DO NOTHING`, w, p, id, f.Version, f.Name, mime, len(f.Data), hash, c.ActorID)
		if err != nil {
			return fail(err)
		}
		if tag.RowsAffected() != 1 {
			return fail(pgx.ErrNoRows)
		}
		if err = s.Put(filestore.Key{Project: p, File: id, Version: f.Version}, f.Data, hash); err != nil {
			return fail(err)
		}
		if _, err = q.db.Exec(ctx, "UPDATE project_files SET current_version=$4 WHERE workspace_id=$1 AND project_id=$2 AND id=$3", w, p, id, f.Version); err != nil {
			return fail(err)
		}
	case "delete", "restore":
		if _, err := q.db.Exec(ctx, "UPDATE project_files SET deleted_at=CASE WHEN $4 THEN now() END WHERE workspace_id=$1 AND project_id=$2 AND id=$3", w, p, id, in.Kind == "delete"); err != nil {
			return fail(err)
		}
	case "link", "unlink", "cover":
		if f.Target == uuid.Nil {
			return fail(ErrInvalidCommand)
		}
	default:
		return fail(ErrInvalidCommand)
	}
	if in.Kind == "link" || in.Kind == "cover" || in.Kind == "unlink" || in.Kind == "put" && (f.Target != uuid.Nil || f.Kind != "") {
		if err := q.fileLink(ctx, w, p, id, f, in.Kind); err != nil {
			return fail(err)
		}
	}
	var sid uuid.UUID
	if c.SessionID != nil {
		sid = *c.SessionID
	}
	receipt, _ := json.Marshal(map[string]any{"file_id": id, "version_id": f.Version})
	body, err := json.Marshal(remote.Response{Session: sid, State: in.Kind, Context: receipt})
	return Reply{Status: 200, Body: body}, nil, err
}
func (q *Queries) fileLink(ctx context.Context, w, p, id uuid.UUID, f FileInput, op string) error {
	if f.Target == uuid.Nil || f.Version == uuid.Nil {
		return ErrInvalidCommand
	}
	var mime string
	if err := q.db.QueryRow(ctx, "SELECT mime FROM file_versions WHERE workspace_id=$1 AND project_id=$2 AND file_id=$3 AND id=$4", w, p, id, f.Version).Scan(&mime); err != nil {
		return err
	}
	var ok bool
	switch f.Kind {
	case "ticket", "delivery", "spec":
		table := "ticket_work"
		if f.Kind == "spec" {
			table = "documents"
		}
		if err := q.db.QueryRow(ctx, "SELECT true FROM "+table+" WHERE workspace_id=$1 AND project_id=$2 AND id=$3", w, p, f.Target).Scan(&ok); err != nil {
			return err
		}
	case "memory", "messenger": // Opaque project-local reference, never a grant.
	default:
		return ErrInvalidCommand
	}
	if op == "unlink" {
		_, e := q.db.Exec(ctx, "DELETE FROM file_refs WHERE workspace_id=$1 AND project_id=$2 AND file_id=$3 AND version_id=$4 AND kind=$5 AND target=$6", w, p, id, f.Version, f.Kind, f.Target)
		return e
	}
	if op == "cover" {
		if f.Kind != "ticket" || !strings.HasPrefix(mime, "image/") {
			return ErrInvalidCommand
		}
		if _, e := q.db.Exec(ctx, "UPDATE file_refs SET cover=false WHERE workspace_id=$1 AND project_id=$2 AND target=$3 AND cover", w, p, f.Target); e != nil {
			return e
		}
	}
	_, e := q.db.Exec(ctx, `INSERT INTO file_refs VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT(workspace_id,project_id,file_id,version_id,kind,target) DO UPDATE SET cover=file_refs.cover OR excluded.cover`, w, p, id, f.Version, f.Kind, f.Target, op == "cover")
	return e
}
