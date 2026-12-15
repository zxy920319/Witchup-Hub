package postgres

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/zxy920319/witchup/internal/core/knowledge"
	"github.com/zxy920319/witchup/migrations"
)

func TestMemorySearch(t *testing.T) {
	ctx, pool := isolatedPool(t)
	sqlDB := stdlib.OpenDBFromPool(pool)
	defer sqlDB.Close()
	provider, err := migrations.Provider(sqlDB)
	check(t, err)
	_, err = provider.Up(ctx)
	check(t, err)
	w, p, source := uuid.New(), uuid.New(), uuid.New()
	q := New(pool)
	check(t, q.CreateWorkspace(ctx, w))
	_, err = q.CreateProject(ctx, CreateProjectParams{WorkspaceID: w, ID: p, ProjectKey: "DEMO", Name: "Demo", DefaultTicketType: "general"})
	check(t, err)
	_, err = pool.Exec(ctx, "INSERT INTO memory_sources VALUES($1,$2,42,'main')", w, source)
	check(t, err)
	index := MemoryIndex{pool, w, source}
	a := strings.Repeat("a", 40)
	project := knowledge.Project{ID: p.String(), Slug: "demo", Key: "DEMO"}
	corpus := &knowledge.Corpus{Registry: &knowledge.Registry{Projects: map[string]knowledge.Project{project.ID: project}}, Commit: a, Documents: map[string]knowledge.Document{}, Blobs: map[string]string{}}
	ids := []string{}
	add := func(id, kind, text string) {
		d := knowledge.Document{ID: id, Path: id + ".md", Type: kind, Title: "Title", Scope: "project", ProjectID: p.String(), Markdown: text, Body: text, BodyLine: 1}
		if kind == "change" {
			d.Metadata = map[string]any{"pr": "17"}
		}
		corpus.Documents[id] = d
		corpus.Blobs[d.Path] = a
		ids = append(ids, id)
	}
	add("project:"+p.String(), "project", "Project summary")
	add("note:a", "note", "设备授权撤销 MEM-05 /api/memory/v1/context\n# Data\nHello\n# Info\nHello\n# Again\nHello")
	add("change:github-42-pr-17", "change", "merged")
	add("note:b", "note", "Read note:a or hello")
	target, err := index.Target(ctx, a)
	check(t, err)
	snap, err := index.Publish(ctx, target, corpus)
	check(t, err)
	for term, want := range map[string]string{"DEMO": ids[0], "授权撤销": ids[1], "MEM-05": ids[1], "/api/memory/v1/context": ids[1], "note:a": ids[1], "#17": ids[2]} {
		hits, err := q.SearchMemory(ctx, w, snap, ids, term, 10)
		check(t, err)
		if len(hits) == 0 || hits[0].DocumentID != want {
			t.Errorf("%s: %v", term, hits)
		}
	}
	hits, err := q.SearchMemory(ctx, w, snap, ids, "HELLO", 50)
	check(t, err)
	if len(hits) != 3 {
		t.Fatal(hits)
	}
	hits, err = q.SearchMemory(ctx, w, snap, ids[3:], "HELLO", 1)
	check(t, err)
	if len(hits) != 1 || hits[0].DocumentID != "note:b" {
		t.Fatal("pre-filter")
	}
	hits, err = q.SearchMemory(ctx, w, snap, ids, "no-such-result", 10)
	check(t, err)
	if len(hits) != 0 {
		t.Fatal(hits)
	}
}
