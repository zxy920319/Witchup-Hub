package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	db "github.com/zxy920319/witchup/internal/adapters/postgres"
)

func TestRetroActionPostgres(t *testing.T) {
	pool := migratedTestPool(t)
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	q := db.New(pool)
	w, p, owner, ticket, report := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	must(q.CreateWorkspace(ctx, w))
	_, err := q.CreateActor(ctx, db.CreateActorParams{WorkspaceID: w, ID: owner, Role: "owner"})
	must(err)
	_, err = q.CreateProject(ctx, db.CreateProjectParams{WorkspaceID: w, ID: p, ProjectKey: "ONE", Name: "Review", DefaultTicketType: "code"})
	must(err)
	_, err = pool.Exec(ctx, "INSERT INTO ticket_work(workspace_id,project_id,id) VALUES ($1,$2,$3)", w, p, ticket)
	must(err)
	s := ownerServer{store: db.Owners{Pool: pool, Workspace: w}, app: &installedCalendar{project: p}}
	c := panelCommand{Action: "retro", Project: p, ID: report, Title: "Check delivery", Body: "Check before merge"}
	save := func(code int) {
		t.Helper()
		data, _ := json.Marshal(c)
		req := httptest.NewRequest("POST", boardPath+"/workspace", bytes.NewReader(data))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		s.workspacePanel(rec, req, owner)
		if rec.Code != code {
			t.Fatalf("%s got %d want %d", c.Kind, rec.Code, code)
		}
		if code == 204 {
			c.Version++
		}
	}
	save(204)
	c = panelCommand{Action: "record", Project: p, ID: uuid.New(), Title: "Check delivery", Kind: "candidate", Body: "Missing package", AppliesTo: "release", Note: report.String() + "@1"}
	save(204)
	c.Kind = "deferred"
	save(204)
	c.Kind = "approved"
	c.TargetKind = "Ticket"
	c.TargetRef = uuid.NewString()
	save(409)
	c.TargetRef = ticket.String()
	save(204)
	c.Kind = "action"
	c.Note = ticket.String()
	save(204)
	c.Version--
	save(409)
	c.Version++
	var count int
	must(pool.QueryRow(ctx, "SELECT count(*) FROM ticket_work WHERE workspace_id=$1 AND project_id=$2", w, p).Scan(&count))
	if count != 1 {
		t.Fatal(count)
	}
}
