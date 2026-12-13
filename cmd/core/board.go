package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const boardPath = "/app/board"

type boardProject struct {
	ID   uuid.UUID
	Name string
}
type boardCard struct {
	ID                             uuid.UUID
	Parent                         *uuid.UUID
	Key, Title, State, Description string
}

func (s *ownerServer) board(w http.ResponseWriter, r *http.Request, owner uuid.UUID) {
	ctx, pool, workspace := r.Context(), s.store.Pool, s.store.Workspace
	w.Header().Set("Content-Type", "application/json")
	if r.Method == "POST" {
		var req struct {
			ID, Project uuid.UUID
			Title       string
		}
		if !readBody(w, r, &req) || req.ID == uuid.Nil || req.Project == uuid.Nil {
			w.WriteHeader(400)
			return
		}
		title := strings.TrimSpace(req.Title)
		if title == "" || utf8.RuneCountInString(title) > 200 || strings.ContainsAny(title, "\x00\r\n") {
			w.WriteHeader(400)
			return
		}
		// Lock the project through the insert so archival cannot race capture.
		// A retry with the same id must match the original owner and content.
		accepted := false
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			var enabled bool
			err := tx.QueryRow(ctx, "SELECT NOT archived FROM projects WHERE workspace_id=$1 AND id=$2 FOR SHARE", workspace, req.Project).Scan(&enabled)
			if err == pgx.ErrNoRows || err == nil && !enabled {
				return nil
			}
			if err != nil {
				return err
			}
			tag, err := tx.Exec(ctx, `INSERT INTO ticket_work(workspace_id,project_id,id)
    VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, workspace, req.Project, req.ID)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return tx.QueryRow(ctx, `SELECT EXISTS(SELECT FROM owner_captures WHERE workspace_id=$1 AND project_id=$2 AND id=$3 AND owner_id=$4 AND title=$5)`, workspace, req.Project, req.ID, owner, title).Scan(&accepted)
			}
			_, err = tx.Exec(ctx, `INSERT INTO owner_captures(workspace_id,project_id,id,owner_id,title) VALUES($1,$2,$3,$4,$5)`, workspace, req.Project, req.ID, owner, title)
			accepted = err == nil
			return err
		})
		if err != nil {
			w.WriteHeader(503)
		} else if !accepted {
			w.WriteHeader(409)
		} else {
			w.WriteHeader(204)
		}
		return
	}
	if r.URL.Path == boardPath {
		rows, err := pool.Query(ctx, `SELECT id,name FROM projects WHERE workspace_id=$1 AND NOT archived ORDER BY id=$2 DESC,name,id`, workspace, s.app.project)
		if err != nil {
			w.WriteHeader(503)
			return
		}
		projects, err := pgx.CollectRows(rows, pgx.RowToStructByPos[boardProject])
		if err != nil {
			w.WriteHeader(503)
			return
		}
		_ = json.NewEncoder(w).Encode(projects)
		return
	}
	project, err := uuid.Parse(strings.TrimPrefix(r.URL.Path, boardPath+"/"))
	if err != nil {
		w.WriteHeader(400)
		return
	}
	// Read state from Core, using the immutable archive for source metadata only.
	rows, err := pool.Query(ctx, `SELECT w.id, l.parent_ticket_id,
 COALESCE(r.record->>'key', 'Inbox · '||left(w.id::text,8)),
 COALESCE(c.title,r.record->>'title',w.id::text),w.state,
 COALESCE(r.record->'definition'->>'description','')
 FROM ticket_work w JOIN projects p ON p.workspace_id=w.workspace_id AND p.id=w.project_id
 LEFT JOIN legacy_records r ON r.workspace_id=w.workspace_id AND r.collection='tickets'
 AND r.source_id=w.id::text AND r.record->>'project_id'=w.project_id::text
 LEFT JOIN legacy_ticket_links l ON l.workspace_id=w.workspace_id AND l.project_id=w.project_id AND l.ticket_id=w.id
 LEFT JOIN owner_captures c ON c.workspace_id=w.workspace_id AND c.project_id=w.project_id AND c.id=w.id
 WHERE w.workspace_id=$1 AND w.project_id=$2 AND NOT p.archived AND NOT COALESCE((r.record->>'archived')::boolean,false)
 ORDER BY c.created_at DESC NULLS LAST,r.ordinal,w.id`, workspace, project)
	if err != nil {
		w.WriteHeader(503)
		return
	}
	cards, err := pgx.CollectRows(rows, pgx.RowToStructByPos[boardCard])
	if err != nil {
		w.WriteHeader(503)
		return
	}
	_ = json.NewEncoder(w).Encode(cards)
}
