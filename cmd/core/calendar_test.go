package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	db "github.com/zxy920319/witchup/internal/adapters/postgres"
	"github.com/zxy920319/witchup/migrations"
)

func TestCalendarRequiresOwner(t *testing.T) {
	view := calendarView{token: uuid.NewString()}
	for _, method := range []string{"GET", "POST"} {
		r := httptest.NewRequest(method, "/calendar/data", nil)
		w := httptest.NewRecorder()
		view.routes(http.NotFoundHandler(), "").ServeHTTP(w, r)
		if w.Code != 401 {
			t.Fatal(w.Code)
		}
	}
}

func TestCalendarBrowser(t *testing.T) {
	if os.Getenv("WITCHUP_TEST_CALENDAR_BROWSER") != "1" || os.Getenv("WITCHUP_TEST_POSTGRES") == "" {
		t.Skip("requires disposable PostgreSQL, built web client and Edge")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	cfg, err := pgxpool.ParseConfig(os.Getenv("WITCHUP_TEST_POSTGRES"))
	if err != nil {
		t.Fatal("invalid test database")
	}
	schema := "calendar_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	must(err)
	defer pool.Close()
	_, err = pool.Exec(ctx, "CREATE SCHEMA "+schema)
	must(err)
	defer func() { _, err := pool.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE"); must(err) }()
	sql := stdlib.OpenDBFromPool(pool)
	defer sql.Close()
	provider, err := migrations.Provider(sql)
	must(err)
	_, err = provider.Up(ctx)
	must(err)
	v := calendarView{pool: pool, workspace: uuid.New(), owner: uuid.New(), project: uuid.New(), token: uuid.NewString()}
	q := db.New(pool)
	must(q.CreateWorkspace(ctx, v.workspace))
	_, err = q.CreateActor(ctx, db.CreateActorParams{WorkspaceID: v.workspace, ID: v.owner, Role: "owner"})
	must(err)
	_, err = q.CreateProject(ctx, db.CreateProjectParams{WorkspaceID: v.workspace, ID: v.project, ProjectKey: "DEMO", Name: "Calendar", DefaultTicketType: "general"})
	must(err)
	id := uuid.New()
	must(q.RegisterTicket(ctx, db.RegisterTicketParams{WorkspaceID: v.workspace, ProjectID: v.project, ID: id}))
	server := httptest.NewServer(v.routes(http.NotFoundHandler(), "../../apps/web/dist"))
	defer server.Close()
	cmd := exec.CommandContext(ctx, "node", "../../apps/web/test/calendar.browser.mjs")
	cmd.Env = append(os.Environ(), "CALENDAR_TEST_URL="+server.URL, "CALENDAR_TEST_TOKEN="+v.token)
	output, err := cmd.CombinedOutput()
	t.Log(strings.ReplaceAll(string(output), v.token, "[redacted]"))
	must(err)
	ticket, err := q.GetWork(ctx, db.GetWorkParams{WorkspaceID: v.workspace, ProjectID: v.project, ID: id})
	must(err)
	if !ticket.DueDate.Valid || ticket.RowVersion != 2 {
		t.Fatal("ticket projection did not update canonical row")
	}
}
