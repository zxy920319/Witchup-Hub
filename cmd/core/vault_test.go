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
)

func TestVaultPostgres(t *testing.T) {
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
	s := ownerServer{store: db.Owners{Pool: pool, Workspace: ws}, app: &installedCalendar{}, host: "hub.test", origin: "https://hub.test"}
	device := uuid.New()
	call := func(path, token string, input any, status int) map[string]any {
		t.Helper()
		data, e := json.Marshal(input)
		must(e)
		r := httptest.NewRequest("POST", "https://hub.test"+path, strings.NewReader(string(data)))
		r.URL.Scheme, r.URL.Host = "", ""
		r.Header.Set("Content-Type", "application/json")
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		if path == "dispatch" {
			s.vaultDispatch(w, r, owner)
		} else if path == "owner" {
			s.vaultOwner(w, r, owner)
		} else {
			s.ServeHTTP(w, r)
		}
		if w.Code != status {
			t.Fatalf("%s: got %d expected %d", path, w.Code, status)
		}
		result := map[string]any{}
		if strings.HasPrefix(w.Body.String(), "{") {
			must(json.Unmarshal(w.Body.Bytes(), &result))
		}
		return result
	}
	code := call("owner", "", map[string]any{"device": device, "action": "pair"}, 200)["code"]
	pair := map[string]any{"device": device, "code": code}
	token := call(vaultPath+"pair", "", pair, 200)["token"].(string)
	call(vaultPath+"pair", "", pair, 401)
	sync := map[string]any{"device": device, "project": p, "agents": []string{"codex"}, "events": []any{}}
	call(vaultPath+"sync", "", sync, 401)
	call(vaultPath+"sync", token, sync, 200)
	task := uuid.New()
	_, err = pool.Exec(ctx, "INSERT INTO ticket_work(workspace_id,project_id,id) VALUES ($1,$2,$3)", ws, p, task)
	must(err)
	order := vaultOrder{ID: uuid.New(), Device: device, Project: p, Task: task, Agent: "codex", Action: "read", File: "README.md", Prompt: "Summarize"}
	call("dispatch", "", order, 200)
	call("dispatch", "", order, 200)
	request := call(vaultPath+"sync", token, sync, 200)["request"].(map[string]any)
	if request["id"] != order.ID.String() {
		t.Fatal("request mismatch")
	}
	order.ID = uuid.New()
	call("dispatch", "", order, 409)
	order.File = "../secret"
	call("dispatch", "", order, 400)
	call("owner", "", map[string]any{"device": device, "action": "revoke"}, 200)
	call(vaultPath+"sync", token, sync, 410)
}
