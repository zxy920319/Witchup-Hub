package main

import (
	"github.com/google/uuid"
	"net/http/httptest"
	"strings"
	"testing"
)

func testMemoryBrowser(t *testing.T, h *ownerServer, p uuid.UUID) {
	t.Helper()
	var session string
	if err := h.store.Pool.QueryRow(t.Context(), "SELECT id::text FROM owner_sessions WHERE workspace_id=$1 AND revoked_at IS NULL AND expires_at>now() LIMIT 1", h.store.Workspace).Scan(&session); err != nil {
		t.Fatal(err)
	}
	call := func(action string, want int) string {
		t.Helper()
		req := httptest.NewRequest("POST", boardPath+"/memory", strings.NewReader(`{"Project":"`+p.String()+`","Action":"`+action+`","Query":"Shared"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.browserMemory(rec, req, session)
		if rec.Code != want {
			t.Fatalf("browser memory %s got %d want %d", action, rec.Code, want)
		}
		return rec.Body.String()
	}
	call("library", 403)
	call("enable", 204)
	for _, op := range []string{"library", "search"} {
		out := call(op, 200)
		if !strings.Contains(out, "spec:demo") || strings.Contains(out, "spec:hidden") || strings.Contains(out, "spec:only") {
			t.Fatal("owner scope", op)
		}
	}
	call("disable", 204)
	call("library", 403)
	call("search", 403)
	call("enable", 204)
	call("library", 200)
	call("disable", 204)
}
func TestOnlyExplicitMemoryCitation(t *testing.T) {
	var l library
	sha := strings.Repeat("a", 40)
	l.citations("T", "recommended a [memory:b@"+sha+"] [memory:a@"+sha+"] [memory:a@short]", map[string]bool{"a": true})
	if len(l.Edges) != 1 || l.Edges[0].To != "a" || l.Edges[0].Kind != "AI 引用" {
		t.Fatal(l.Edges)
	}
}
func TestMemoryRelations(t *testing.T) {
	l := library{Nodes: []memoryNode{{ID: "a", Path: "data/a.md"}, {ID: "b", Path: "data/b.md"}, {ID: "task"}}}
	l.connect([]sourceDoc{{ID: "a", Source: "data/a.md", Text: "[B](b.md) [B](b.md) [hidden](c.md) `[example](b.md)`", Task: "T", Ref: "T"}}, map[string]string{"T": "task"})
	if len(l.Edges) != 3 || l.Edges[2].Kind != "来源" || l.Edges[0].To != "b" || l.Edges[1].From != "task" {
		t.Fatal(l.Edges)
	}
}
