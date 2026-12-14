package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/zxy920319/witchup/internal/adapters/githubapp"
	db "github.com/zxy920319/witchup/internal/adapters/postgres"
	"github.com/zxy920319/witchup/migrations"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestChangeExport(t *testing.T) {
	at := time.Date(2026, 7, 1, 23, 10, 0, 0, time.UTC)
	c := changeRow{ID: uuid.New(), Merged: &at, Status: "merged", Number: 72, Data: changeData{Title: "abc\r## forged", Body: "\n### [PR #77]\n<script>"}}
	got := renderChanges([]changeRow{c, {Status: "closed"}})
	if !strings.Contains(got, "## 2026-07-02") || strings.Contains(got, "\n## forged") || strings.Count(got, "\n### [PR") != 1 || !strings.Contains(got, c.ID.String()) {
		t.Fatal(got)
	}
}

func TestDeliveryPostgres(t *testing.T) {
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
	_, err = pool.Exec(ctx, "INSERT INTO repository_bindings(workspace_id,project_id,binding_id,revision,github_id,full_name,canonical_branch,merge_method) VALUES($1,$2,$3,1,1478474222,'zxy920319/Witchup-Hub','main','merge')", ws, p, uuid.New())
	must(err)
	server := ownerServer{store: db.Owners{Pool: pool, Workspace: ws}}
	link := "https://github.com/zxy920319/Witchup-Hub/pull/72"
	cmd := panelCommand{Action: "import", Body: link, ID: uuid.New(), Project: p}
	now := time.Now().UTC().Truncate(time.Second)
	pull := githubapp.Pull{Number: 72, URL: link, State: "closed", Merged: true, MergedAt: &now, Updated: now, SHA: strings.Repeat("a", 40), Title: "Example"}
	pull.Base.Repo = githubapp.RepoInfo{ID: 1478474222, FullName: "zxy920319/Witchup-Hub"}
	if path := os.Getenv("WITCHUP_PR72_FIXTURE"); path != "" {
		raw, e := os.ReadFile(path)
		must(e)
		pull = githubapp.Pull{}
		must(json.Unmarshal(raw, &pull))
		if pull.SHA != "f9f0cbc4bdefa4c993e0a71bd4ebbac43c44b536" {
			t.Fatal("unexpected PR")
		}
	}
	reader := func(_ context.Context, s githubapp.PRSource) (githubapp.Pull, error) { return pull, pull.Validate(s) }
	get := func(format string) string {
		w := httptest.NewRecorder()
		path := boardPath + "/workspace/changes/" + p.String()
		if format == "md" {
			path += "/CHANGELOG.md"
		}
		r := httptest.NewRequest("GET", path, nil)
		r.TLS = &tls.ConnectionState{}
		server.host = r.Host
		if !server.trusted(r) {
			t.Fatal("owner transport rejected delivery path")
		}
		server.board(w, r, owner)
		if w.Code != 200 {
			t.Fatal(w.Code)
		}
		return w.Body.String()
	}
	denied := func(context.Context, githubapp.PRSource) (githubapp.Pull, error) {
		return githubapp.Pull{}, githubapp.ErrDenied
	}
	must(server.importChange(ctx, owner, cmd, denied))
	if !strings.Contains(get("json"), "pending") || strings.Contains(get("md"), "PR #") {
		t.Fatal("pending became delivery")
	}
	cmd.ID = uuid.New()
	done := make(chan error, 4)
	for i := 0; i < 4; i++ {
		c := cmd
		if i > 1 {
			c.ID = uuid.New()
		}
		go func() { done <- server.importChange(ctx, owner, c, reader) }()
	}
	for i := 0; i < 4; i++ {
		must(<-done)
	}
	var rows []changeRow
	must(json.Unmarshal([]byte(get("json")), &rows))
	if len(rows) != 1 || rows[0].SHA != pull.SHA {
		t.Fatal("invalid merge")
	}
	note := panelCommand{Action: "annotate", ID: uuid.New(), Project: p, Body: rows[0].ID.String(), Note: "Follow-up"}
	must(server.writeChange(ctx, owner, note))
	must(server.writeChange(ctx, owner, note))
	cmd.ID = uuid.New()
	must(server.importChange(ctx, owner, cmd, reader))
	event := uuid.New()
	src, err := githubapp.ParsePR(link, 1478474222)
	must(err)
	if server.ingest(ctx, event, src, denied) == nil {
		t.Fatal("delivery lost on revoked access")
	}
	must(server.ingest(ctx, event, src, reader))
	must(server.ingest(ctx, event, src, denied))
	bad := src
	bad.Remote.ID++
	must(server.ingest(ctx, uuid.New(), bad, denied))
	var outcome string
	must(pool.QueryRow(ctx, "SELECT outcome FROM delivery_inbox WHERE github_id=$1", bad.Remote.ID).Scan(&outcome))
	if outcome != "unmapped" {
		t.Fatal(outcome)
	}
	md := get("md")
	if strings.Count(md, "Follow-up") != 1 || strings.Count(md, "### [PR #72]") != 1 || !strings.Contains(md, pull.Title) {
		t.Fatal(md)
	}
	pull.Merged = false
	pull.MergedAt = nil
	pull.State = "open"
	cmd.ID = uuid.New()
	if server.importChange(ctx, owner, cmd, reader) == nil || md != get("md") {
		t.Fatal("regression")
	}
	var count int
	must(pool.QueryRow(ctx, "SELECT count(*) FROM ticket_work WHERE workspace_id=$1", ws).Scan(&count))
	if count != 0 {
		t.Fatal("import created ticket")
	}
	captureID := uuid.New()
	for _, title := range []string{"直接工作", "直接工作", "冲突"} {
		raw, _ := json.Marshal(map[string]any{"ID": captureID, "Project": p, "Title": title})
		r := httptest.NewRequest("POST", boardPath, strings.NewReader(string(raw)))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		server.board(w, r, owner)
		if title == "冲突" && w.Code != 409 || title != "冲突" && w.Code != 204 {
			t.Fatal(w.Code)
		}
	}
	must(pool.QueryRow(ctx, "SELECT count(*) FROM ticket_work WHERE workspace_id=$1", ws).Scan(&count))
	if count != 1 {
		t.Fatal("capture replay")
	}
	for i := 0; i < 2; i++ {
		raw, _ := json.Marshal(map[string]any{"ID": uuid.New(), "Project": p, "Title": "Another"})
		r := httptest.NewRequest("POST", boardPath, strings.NewReader(string(raw)))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		server.board(w, r, owner)
		if w.Code != 204 {
			t.Fatal(w.Code)
		}
	}
	list := func() []uuid.UUID {
		r := httptest.NewRequest("GET", boardPath+"/"+p.String(), nil)
		w := httptest.NewRecorder()
		server.board(w, r, owner)
		if w.Code != 200 {
			t.Fatal(w.Code)
		}
		var items []struct{ ID uuid.UUID }
		must(json.Unmarshal(w.Body.Bytes(), &items))
		var order []uuid.UUID
		for _, it := range items {
			order = append(order, it.ID)
		}
		return order
	}
	ids := list()
	move := func(request uuid.UUID) int {
		raw, _ := json.Marshal(db.BoardEdit{ID: ids[2], Request: request, Version: 1, Project: p, Title: "Another", Tags: []string{}, Placement: &db.Placement{Expected: ids, Anchor: ids[1]}})
		r := httptest.NewRequest("POST", boardPath+"/edit", strings.NewReader(string(raw)))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		server.board(w, r, owner)
		return w.Code
	}
	req := uuid.New()
	if code := move(req); code != 204 {
		t.Fatal("move", code)
	}
	if move(req) != 204 || move(uuid.New()) != 409 {
		t.Fatal("move replay/conflict")
	}
	after := list()
	if after[0] != ids[0] || after[1] != ids[2] || after[2] != ids[1] {
		t.Fatal(ids, after)
	}
	_, err = provider.DownTo(ctx, 18)
	must(err)
	_, err = provider.Up(ctx)
	must(err)
}
