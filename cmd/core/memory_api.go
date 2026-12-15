package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	db "github.com/zxy920319/witchup/internal/adapters/postgres"
	"github.com/zxy920319/witchup/internal/core/knowledge"
)

const memoryPrefix = "/api/memory/v1/"

type memoryResult map[string]any

func memoryError(w http.ResponseWriter, status int) {
	code := map[int]string{400: "invalid_request", 401: "unauthenticated", 404: "not_found", 409: "snapshot_changed", 422: "budget_exceeded", 503: "unavailable"}[status]
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(memoryResult{"code": code, "message": http.StatusText(status)})
}

func memoryFields(d knowledge.Document) memoryResult {
	origin := memoryResult{"scope": d.Scope}
	if d.ProjectID != "" {
		origin["project_id"] = d.ProjectID
	}
	if d.SpaceID != "" {
		origin["space_id"] = d.SpaceID
	}
	return memoryResult{"document_id": d.ID, "path": d.Path, "title": d.Title, "origin": origin}
}

func memoryPassage(v *db.MemoryView, c knowledge.Chunk) memoryResult {
	out := memoryFields(v.Documents[c.DocumentID])
	out["chunk_id"], out["heading_path"], out["start_line"], out["end_line"] = c.ID, c.HeadingPath, c.StartLine, c.EndLine
	out["text"] = c.Text
	return out
}

type memoryRequest struct {
	kind, id, snapshot string
	project            uuid.UUID
	shared             bool
}

func parseMemory(r *http.Request) (memoryRequest, bool) {
	var req memoryRequest
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, memoryPrefix), "/")
	if r.Method != "GET" || len(parts) < 2 || parts[1] == "" {
		return req, false
	}
	req.kind = parts[0]
	req.id = parts[1]
	req.shared = true
	var project string
	switch req.kind {
	case "projects":
		if len(parts) != 3 || parts[2] != "spaces" || r.URL.RawQuery != "" {
			return req, false
		}
		project = req.id
	case "documents", "chunks":
		if len(parts) != 2 {
			return req, false
		}
		q, err := url.ParseQuery(r.URL.RawQuery)
		if err != nil {
			return req, false
		}
		for key, list := range q {
			if len(list) != 1 || list[0] == "" {
				return req, false
			}
			switch key {
			case "include_shared":
				if list[0] != "false" && list[0] != "true" {
					return req, false
				}
				req.shared = list[0] == "true"
			case "project_id":
				project = list[0]
			case "snapshot":
				req.snapshot = list[0]
			default:
				return req, false
			}
		}
		if req.snapshot == "" {
			return req, false
		}
	default:
		return req, false
	}
	id, err := uuid.Parse(project)
	req.project = id
	return req, err == nil && id != uuid.Nil && strings.EqualFold(id.String(), project)
}

func (s *ownerServer) memoryAPI(w http.ResponseWriter, r *http.Request) {
	raw := r.Header.Get("Authorization")
	token, ok := strings.CutPrefix(raw, "Bearer ")
	if !ok || token == "" || !single(r, "Authorization", raw) || len(r.Header.Values("Cookie")) != 0 {
		memoryError(w, 401)
		return
	}
	req, ok := parseMemory(r)
	if !ok {
		memoryError(w, 400)
		return
	}
	ctx := r.Context()
	grants := db.Grants{Owners: s.store, Keys: s.keys}
	who, err := grants.AuthorizeMemory(ctx, req.project, token)
	if errors.Is(err, db.ErrGrant) {
		memoryError(w, 401)
		return
	}
	if err != nil || s.memorySource == nil {
		memoryError(w, 503)
		return
	}
	index := s.store.MemoryIndex(s.memorySource.RepositoryID, s.memorySource.Branch)
	v, err := index.View(ctx, who, req.shared)
	if errors.Is(err, pgx.ErrNoRows) {
		memoryError(w, 404)
		return
	}
	if err != nil {
		memoryError(w, 503)
		return
	}
	q := db.New(s.store.Pool)
	var out memoryResult
	switch req.kind {
	case "projects":
		includes := []string{}
		for _, id := range v.Project.Includes {
			if _, ok := v.Documents[id]; ok {
				includes = append(includes, id)
			}
		}
		out = memoryResult{"project_id": v.Project.ID, "spaces": append([]string{}, v.Project.Spaces...), "includes": includes}
	case "documents":
		var d knowledge.Document
		d, err = q.MemoryDocument(ctx, v, req.id)
		out = memoryFields(d)
		out["markdown"] = d.Markdown
	case "chunks":
		var c knowledge.Chunk
		c, err = q.MemoryChunk(ctx, v, req.id)
		out = memoryPassage(v, c)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		memoryError(w, 404)
		return
	}
	if err != nil {
		memoryError(w, 503)
		return
	}
	active, err := index.Active(ctx)
	if err != nil || active.ID != v.Snapshot {
		memoryError(w, 503)
		return
	}
	if req.kind != "projects" {
		if req.snapshot != v.Snapshot.String() {
			memoryError(w, 409)
			return
		}
		out["snapshot"], out["commit"] = v.Snapshot.String(), v.Commit
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}
