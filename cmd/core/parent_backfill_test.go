package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/pressly/goose/v3"
	db "github.com/zxy920319/WuMode-Hub/internal/adapters/postgres"
)

// Keep this project for the browser's project switch and lane assertions.
func testParentBackfill(t *testing.T, ctx context.Context, h *ownerServer, cookie *http.Cookie, provider *goose.Provider) {
	t.Helper()
	pool, w, p := h.store.Pool, h.store.Workspace, uuid.New()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	exec := func(query string, args ...any) { t.Helper(); _, err := pool.Exec(ctx, query, args...); must(err) }
	_, err := db.New(pool).CreateProject(ctx, db.CreateProjectParams{WorkspaceID: w, ID: p, ProjectKey: "SECOND", Name: "Second", DefaultTicketType: "general"})
	must(err)
	exec("INSERT INTO legacy_imports VALUES ($1,now(),repeat('0',64),'{}') ON CONFLICT DO NOTHING", w)
	ordinal := 8000
	card := func(title, state string, parent uuid.UUID, archived bool) uuid.UUID {
		id := uuid.New()
		ordinal++
		meta, err := json.Marshal(map[string]any{"id": id, "project_id": p, "type": "general", "title": title, "archived": archived, "definition": map[string]any{}})
		must(err)
		exec("INSERT INTO ticket_work(workspace_id,project_id,id,state) VALUES($1,$2,$3,$4)", w, p, id, state)
		exec(`INSERT INTO legacy_records VALUES($1,'tickets',$2,$3,$4::text::json,encode(sha256(convert_to($4,'UTF8')),'hex'))`, w, ordinal, id.String(), string(meta))
		if parent != uuid.Nil {
			exec("INSERT INTO legacy_ticket_links VALUES($1,$2,$3,$4)", w, p, id, parent)
		}
		return id
	}
	root := card("Backfilled collection", "todo", uuid.Nil, false)
	middle := card("Backfilled group", "backlog", root, false)
	leaf := card("Existing work", "in_progress", middle, false)
	card("Another active task", "in_progress", middle, false)
	owner := card("Owner override", "todo", uuid.Nil, false)
	card("Ongoing work", "in_progress", owner, false)
	exec(`INSERT INTO owner_board_moves(workspace_id,project_id,ticket_id,version,actor_id,previous_state,state,note)
 SELECT $1,$2,$3,1,id,'in_progress','todo','' FROM actors WHERE workspace_id=$1 AND role='owner'`, w, p, owner)
	archived := card("Archived", "todo", uuid.Nil, true)
	cancelled := card("Cancelled", "cancelled", uuid.Nil, false)
	for _, id := range []uuid.UUID{archived, cancelled} {
		card("Excluded child", "in_progress", id, false)
	}
	pending := card("Waiting", "todo", uuid.Nil, false)
	card("Blocked only", "blocked", pending, false)

	h.app = &installedCalendar{project: p}
	defer func() { h.app = nil }()
	// Exercise receipted edits on the old schema, including the version
	// indirection needed to recognize a manual return after a rename.
	edit := func(e db.BoardEdit) {
		t.Helper()
		e.Project, e.Request, e.Version = p, uuid.New(), 1
		data, err := json.Marshal(e)
		must(err)
		req := httptest.NewRequest("POST", boardPath+"/edit", strings.NewReader(string(data)))
		req.Host = "core.test"
		req.TLS = &tls.ConnectionState{}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "https://core.test")
		req.Header.Set("X-CSRF-Token", csrf(cookie.Value))
		req.AddCookie(cookie)
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		if rr.Code != 204 {
			t.Fatalf("fixture edit: %d", rr.Code)
		}
	}
	edit(db.BoardEdit{ID: owner, Title: "Owner override", Description: "edited after return", Tags: []string{}})
	moved := card("Moved work", "in_progress", pending, false)
	edit(db.BoardEdit{ID: moved, Move: true, Parent: &middle})
	get := func(path string, dest any) {
		t.Helper()
		req := httptest.NewRequest("GET", boardPath+path, nil)
		req.Host = "core.test"
		req.TLS = &tls.ConnectionState{}
		req.AddCookie(cookie)
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		if rr.Code != 200 {
			t.Fatalf("board read %s: %d", path, rr.Code)
		}
		must(json.Unmarshal(rr.Body.Bytes(), dest))
	}
	// Current board queries require the new schema. Inspect the v49 baseline directly.
	before := map[uuid.UUID]string{}
	for _, id := range []uuid.UUID{root, middle, leaf} {
		var state string
		must(pool.QueryRow(ctx, "SELECT state FROM ticket_work WHERE project_id=$1 AND id=$2", p, id).Scan(&state))
		before[id] = state
	}
	if before[root] != "todo" || before[middle] != "backlog" || before[leaf] != "in_progress" {
		t.Fatal("unexpected baseline", before)
	}
	_, err = provider.Up(ctx)
	must(err)
	var cards []boardCard
	get("/"+p.String(), &cards)
	after := map[uuid.UUID]boardCard{}
	for _, c := range cards {
		after[c.ID] = c
	}
	for id, state := range map[uuid.UUID]string{root: "in_progress", middle: "in_progress", leaf: "in_progress", owner: "todo", archived: "todo", cancelled: "cancelled", pending: "todo"} {
		v := int64(1)
		if id == root || id == middle || id == owner {
			v++
		}
		if after[id].State != state || after[id].Version != v {
			t.Fatalf("card %s: got %s v%d", id, after[id].State, after[id].Version)
		}
	}
	if !after[archived].Archived {
		t.Fatal("restored archive")
	}
	for _, id := range []uuid.UUID{root, middle} {
		var detail []boardCard
		get("/"+p.String()+"/"+id.String(), &detail)
		var byKey []boardCard
		get("/"+p.String()+"/"+strings.ToLower(after[id].Key), &byKey)
		if len(byKey) != 1 || byKey[0].ID != id || !strings.HasPrefix(byKey[0].Key, "SECOND-") {
			t.Fatal("key lookup failed")
		}
		if len(detail) != 1 || len(detail[0].Activity) != 1 || !strings.Contains(detail[0].Activity[0], "migration-00050") || !strings.Contains(detail[0].Activity[0], "descendant was already in progress") || len(detail[0].Evidence) != 0 || detail[0].Assignee != "" {
			t.Fatal("missing backfill or fabricated work", detail)
		}
	}
	history, err := db.New(pool).ProjectHistory(ctx, w, p, uuid.Nil, root)
	must(err)
	var result struct {
		Repairs []struct {
			Ticket     uuid.UUID `json:"ticket_id"`
			Descendant uuid.UUID `json:"descendant_id"`
		} `json:"parent_backfills"`
	}
	must(json.Unmarshal(history, &result))
	if len(result.Repairs) != 1 || result.Repairs[0].Ticket != root || result.Repairs[0].Descendant == uuid.Nil {
		t.Fatal("missing or unscoped repair history")
	}
	exec("TRUNCATE ticket_numbers")
	if _, err = provider.DownTo(ctx, 49); err == nil {
		t.Fatal("downgrade discarded audit")
	}
	// Only the disposable schema needs to exercise older rollback guards.
	exec("TRUNCATE parent_backfills")
	_, err = provider.Up(ctx)
	must(err)
}
