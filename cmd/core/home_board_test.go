package main

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	db "github.com/zxy920319/witchup/internal/adapters/postgres"
	"github.com/zxy920319/witchup/migrations"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestHomeBoardPostgres(t *testing.T) {
	url := os.Getenv("WITCHUP_TEST_POSTGRES")
	if url == "" {
		t.Skip("requires disposable postgres")
	}
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	cfg, err := pgxpool.ParseConfig(url)
	must(err)
	schema := "changes_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	must(err)
	defer pool.Close()
	_, err = pool.Exec(ctx, "CREATE SCHEMA "+schema)
	must(err)
	defer pool.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
	sql := stdlib.OpenDBFromPool(pool)
	defer sql.Close()
	provider, err := migrations.Provider(sql)
	must(err)
	_, err = provider.Up(ctx)
	must(err)
	q := db.New(pool)
	ws, p, owner := uuid.New(), uuid.New(), uuid.New()
	must(q.CreateWorkspace(ctx, ws))
	_, err = q.CreateActor(ctx, db.CreateActorParams{WorkspaceID: ws, ID: owner, Role: "owner"})
	must(err)
	_, err = q.CreateProject(ctx, db.CreateProjectParams{WorkspaceID: ws, ID: p, ProjectKey: "TEST", Name: "Hub", DefaultTicketType: "code"})
	must(err)
	s := ownerServer{store: db.Owners{Pool: pool, Workspace: ws}, app: &installedCalendar{project: p}}
	read := func(path string) []byte {
		t.Helper()
		rec := httptest.NewRecorder()
		s.board(rec, httptest.NewRequest("GET", boardPath+path, nil), owner)
		if rec.Code != 200 {
			t.Fatal(rec.Code, path)
		}
		return rec.Body.Bytes()
	}
	type summary struct {
		ID    uuid.UUID
		Cards []struct {
			ID                uuid.UUID
			State, Title, Due string
		}
	}
	var projects []summary
	done, blocked := uuid.New(), uuid.New()
	_, err = pool.Exec(ctx, `INSERT INTO ticket_work(workspace_id,project_id,id,state,due_date)
 VALUES($1,$2,$3,'done',null),($1,$2,$4,'blocked',null),($1,$2,gen_random_uuid(),'cancelled',date '2026-01-01'),($1,$2,gen_random_uuid(),'todo',date '2026-01-02')`, ws, p, done, blocked)
	must(err)
	path := "/home/2026-01-01"
	must(json.Unmarshal(read(path), &projects))
	if len(projects) != 1 || len(projects[0].Cards) != 1 || projects[0].Cards[0].ID != blocked {
		t.Fatal(projects)
	}
	must(json.Unmarshal(read("/home/2026-01-02/"+done.String()), &projects))
	if len(projects[0].Cards) != 3 {
		t.Fatal(projects)
	}
	_, err = pool.Exec(ctx, "UPDATE projects SET archived=true WHERE workspace_id=$1 AND id=$2", ws, p)
	must(err)
	must(json.Unmarshal(read(path+"/"+done.String()), &projects))
	if len(projects) != 0 {
		t.Fatal("archived project leaked")
	}
	if os.Getenv("WITCHUP_TEST_HOME_SCALE") != "1" {
		return
	}
	for _, count := range []int{1, 10, 100} {
		for _, n := range []int{1000, 10000} {
			w := uuid.New()
			must(q.CreateWorkspace(ctx, w))
			s.store.Workspace = w
			_, err = pool.Exec(ctx, `INSERT INTO projects(workspace_id,id,project_key,name,default_ticket_type)
 SELECT $1,gen_random_uuid(),'HOME'||i,'Home '||i,'general' FROM generate_series(1,$2::int)i`, w, count)
			must(err)
			_, err = pool.Exec(ctx, `WITH tickets AS (
 INSERT INTO ticket_work(workspace_id,project_id,id,state)
 SELECT $1,p.id,gen_random_uuid(),CASE WHEN i%10=0 THEN 'in_progress' ELSE 'done' END
 FROM projects p CROSS JOIN generate_series(1,$2::int)i WHERE p.workspace_id=$1 RETURNING id)
 SELECT count(*) FROM tickets`, w, n/count)
			must(err)
			start := time.Now()
			payload := read(path)
			elapsed := time.Since(start)
			must(json.Unmarshal(payload, &projects))
			if len(projects) != count {
				t.Fatal("project count")
			}
			old := len(read(""))
			for _, pr := range projects {
				if len(pr.Cards) != n/count/10 {
					t.Fatal("active count")
				}
				old += len(read("/" + pr.ID.String()))
			}
			t.Logf("HOME_SCALE projects=%d cards=%d bytes=%d->%d summary=%s", count, n, old, len(payload), elapsed)
		}
	}
}
