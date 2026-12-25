package main

import (
	"bytes"
	"encoding/json"
	"github.com/google/uuid"
	db "github.com/zxy920319/WuMode-Hub/internal/adapters/postgres"
	"net/http/httptest"
	"testing"
)

func TestBoardPropertiesPostgres(t *testing.T) {
	pool := migratedTestPool(t)
	ctx := t.Context()
	ws, p, other, owner, id := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	q := db.New(pool)
	if err := q.CreateWorkspace(ctx, ws); err != nil {
		t.Fatal(err)
	}
	if _, err := q.CreateActor(ctx, db.CreateActorParams{WorkspaceID: ws, ID: owner, Role: "owner"}); err != nil {
		t.Fatal(err)
	}
	for i, key := range map[uuid.UUID]string{p: "ONE", other: "TWO"} {
		if _, err := q.CreateProject(ctx, db.CreateProjectParams{WorkspaceID: ws, ID: i, ProjectKey: key, Name: key, DefaultTicketType: "code"}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.Exec(ctx, "INSERT INTO ticket_work(workspace_id,project_id,id) VALUES ($1,$2,$3)", ws, p, id); err != nil {
		t.Fatal(err)
	}
	s := ownerServer{store: db.Owners{Pool: pool, Workspace: ws}, app: &installedCalendar{project: p}}
	send := func(project uuid.UUID, version int, data any, status int) string {
		t.Helper()
		body, _ := json.Marshal(map[string]any{"Project": project, "Version": version, "Data": data})
		r := httptest.NewRequest("POST", boardPath+"/properties", bytes.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		s.board(rec, r, owner)
		if rec.Code != status {
			t.Fatalf("want %d got %d", status, rec.Code)
		}
		return rec.Body.String()
	}
	d := boardProperties{Fields: []propertyField{{Name: "budget", Kind: "number"}}, Values: map[uuid.UUID]map[string]string{id: {"budget": "55"}}}
	d.Labels = make([]struct{ Name, Color, Description string }, 0)
	send(p, 0, d, 204)
	send(other, 0, d, 409)
	send(p, 0, d, 409)
	if !bytes.Contains([]byte(send(p, 0, nil, 200)), []byte("budget")) || bytes.Contains([]byte(send(other, 0, nil, 200)), []byte("budget")) {
		t.Fatal("project isolation")
	}
	d.Values[id]["budget"] = "nan"
	send(p, 1, d, 400)
	rec := httptest.NewRecorder()
	s.workspacePanel(rec, httptest.NewRequest("GET", boardPath+"/workspace/archives/"+p.String(), nil), owner)
	if rec.Code != 200 || rec.Body.String() != "[]" {
		t.Fatal(rec.Code, rec.Body.String())
	}
}
