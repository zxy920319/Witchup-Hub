package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	db "github.com/zxy920319/witchup/internal/adapters/postgres"
)

type promptRequest struct {
	Kind    string    `json:"kind"`
	ID      uuid.UUID `json:"id"`
	Key     uuid.UUID `json:"request_id"`
	Version int64     `json:"version"`
	Title   string    `json:"title"`
	Body    string    `json:"body"`
	Query   string    `json:"query"`
	Offset  int       `json:"offset"`
}

func (s *ownerServer) waza(w http.ResponseWriter, r *http.Request, owner uuid.UUID) {
	var in promptRequest
	if !readLimited(w, r, &in, 512<<10) || in.Offset < 0 || strings.ContainsRune(in.Title+in.Body+in.Query, 0) {
		w.WriteHeader(400)
		return
	}
	ctx, pool, ws := r.Context(), s.store.Pool, s.store.Workspace
	w.Header().Set("Cache-Control", "no-store")
	if in.Kind == "list" {
		var out []byte
		err := pool.QueryRow(ctx, `SELECT coalesce(json_agg(p),'[]') FROM (
 SELECT id,title,body,version FROM waza_prompts WHERE workspace_id=$1
 AND (strpos(lower(title),lower($2))>0 OR strpos(lower(body),lower($2))>0)
 ORDER BY updated_at DESC,id LIMIT 25 OFFSET $3) p`, ws, in.Query, in.Offset).Scan(&out)
		if err != nil {
			w.WriteHeader(503)
			return
		}
		w.Write(out)
		return
	}
	in.Title = strings.TrimSpace(in.Title)
	if in.ID == uuid.Nil || in.Key == uuid.Nil || in.Version < 0 ||
		!(in.Kind == "delete" && in.Version > 0 || in.Kind == "save" && in.Title != "" && utf8.RuneCountInString(in.Title) <= 160 && strings.TrimSpace(in.Body) != "" && utf8.RuneCountInString(in.Body) <= 32000) {
		w.WriteHeader(400)
		return
	}
	raw, _ := json.Marshal(in)
	cmd := db.Command{WorkspaceID: ws, ProjectID: s.app.project, ActorID: owner, Key: in.Key, Operation: "POST /app/board/waza", Payload: raw}
	reply, _, err := db.ExecuteOnce(ctx, pool, cmd, func(ctx context.Context, q *db.Queries) (db.Reply, []db.Message, error) {
		return q.ChangePrompt(ctx, ws, in.ID, in.Version, in.Title, in.Body, in.Kind == "delete")
	})
	switch {
	case errors.Is(err, db.ErrKeyReused), errors.Is(err, db.ErrPromptChanged):
		w.WriteHeader(409)
	case err != nil:
		w.WriteHeader(503)
	default:
		w.Write(reply.Body)
	}
}
