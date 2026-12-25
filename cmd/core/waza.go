package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	db "github.com/zxy920319/WuMode-Hub/internal/adapters/postgres"
)

type promptRequest struct {
	Combo   bool        `json:"combo,omitempty"`
	Steps   []uuid.UUID `json:"steps,omitempty"`
	Kind    string      `json:"kind"`
	ID      uuid.UUID   `json:"id"`
	Key     uuid.UUID   `json:"request_id"`
	Version int64       `json:"version"`
	Title   string      `json:"title"`
	Body    string      `json:"body"`
	Query   string      `json:"query"`
	Offset  int         `json:"offset"`
}

func (s *ownerServer) waza(w http.ResponseWriter, r *http.Request, owner uuid.UUID) {
	var in promptRequest
	if !readLimited(w, r, &in, 512<<10) || in.Offset < 0 || strings.ContainsRune(in.Title+in.Body+in.Query, 0) {
		w.WriteHeader(400)
		return
	}
	ctx, pool, ws := r.Context(), s.store.Pool, s.store.Workspace
	w.Header().Set("Cache-Control", "no-store")
	if in.Kind == "choices" || in.Kind == "get" {
		var out []byte
		var err error
		if in.Kind == "choices" {
			err = pool.QueryRow(ctx, `SELECT coalesce(json_agg(p),'[]') FROM (SELECT id,title FROM waza_prompts WHERE workspace_id=$1 ORDER BY title,id) p`, ws).Scan(&out)
		} else {
			err = pool.QueryRow(ctx, `SELECT to_json(body) FROM waza_prompts WHERE workspace_id=$1 AND id=$2`, ws, in.ID).Scan(&out)
		}
		if errors.Is(err, pgx.ErrNoRows) {
			w.WriteHeader(404)
			return
		}
		if err != nil {
			w.WriteHeader(503)
			return
		}
		w.Write(out)
		return
	}
	if in.Kind == "list" {
		var out []byte
		sql := `SELECT coalesce(json_agg(p),'[]') FROM (
 SELECT id,title,body,version FROM waza_prompts WHERE workspace_id=$1
 AND (strpos(lower(title),lower($2))>0 OR strpos(lower(body),lower($2))>0)
 ORDER BY updated_at DESC,id LIMIT 25 OFFSET $3) p`
		if in.Combo {
			sql = `SELECT coalesce(json_agg(p),'[]') FROM (
 SELECT c.id,c.title,c.version,
 ARRAY(SELECT s.prompt_id FROM waza_steps s WHERE s.workspace_id=c.workspace_id AND s.combo_id=c.id ORDER BY s.position) AS steps
 FROM waza_combos c WHERE c.workspace_id=$1 AND strpos(lower(c.title),lower($2))>0
 ORDER BY c.updated_at DESC,c.id LIMIT 25 OFFSET $3) p`
		}
		err := pool.QueryRow(ctx, sql, ws, in.Query, in.Offset).Scan(&out)
		if err != nil {
			w.WriteHeader(503)
			return
		}
		w.Write(out)
		return
	}
	in.Title = strings.TrimSpace(in.Title)
	validContent := strings.TrimSpace(in.Body) != "" && utf8.RuneCountInString(in.Body) <= 32000
	if in.Combo {
		validContent = len(in.Steps) > 0
	}
	if in.ID == uuid.Nil || in.Key == uuid.Nil || in.Version < 0 ||
		!(in.Kind == "delete" && in.Version > 0 || in.Kind == "save" && in.Title != "" && utf8.RuneCountInString(in.Title) <= 160 && validContent) {
		w.WriteHeader(400)
		return
	}
	raw, _ := json.Marshal(in)
	cmd := db.Command{WorkspaceID: ws, ProjectID: s.app.project, ActorID: owner, Key: in.Key, Operation: "POST /app/board/waza", Payload: raw}
	reply, _, err := db.ExecuteOnce(ctx, pool, cmd, func(ctx context.Context, q *db.Queries) (db.Reply, []db.Message, error) {
		if in.Combo {
			return q.ChangeCombo(ctx, ws, in.ID, in.Version, in.Title, in.Steps, in.Kind == "delete")
		}
		return q.ChangePrompt(ctx, ws, in.ID, in.Version, in.Title, in.Body, in.Kind == "delete")
	})
	var pgErr *pgconn.PgError
	switch {
	case errors.As(err, &pgErr) && pgErr.Code == "23503" && pgErr.ConstraintName == "waza_steps_workspace_id_prompt_id_fkey":
		if in.Combo {
			w.WriteHeader(409)
		} else {
			w.WriteHeader(422)
		}
	case errors.Is(err, db.ErrKeyReused), errors.Is(err, db.ErrPromptChanged):
		w.WriteHeader(409)
	case err != nil:
		w.WriteHeader(503)
	default:
		w.Write(reply.Body)
	}
}
