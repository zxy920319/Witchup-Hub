package postgres

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/zxy920319/WuMode-Hub/internal/core/knowledge"
	"github.com/zxy920319/WuMode-Hub/migrations"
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
	var long strings.Builder
	for i := range 50 {
		fmt.Fprintf(&long, "# Section %d\nvariety variety variety\n", i)
	}
	add("note:long", "note", strings.TrimSpace(long.String()))
	add("note:short", "note", "variety")
	if n := len(knowledge.SplitDocument(corpus.Documents["note:long"])); n != 50 {
		t.Fatal("long fixture chunks", n)
	}
	add("note:repeated", "note", strings.Repeat("# Section\nidentical\n", 50))
	target, err := index.Target(ctx, a)
	check(t, err)
	snap, err := index.Publish(ctx, target, corpus)
	check(t, err)
	var repeated int
	check(t, pool.QueryRow(ctx, "SELECT count(DISTINCT chunk_id) FROM memory_chunks WHERE workspace_id=$1 AND snapshot_id=$2 AND document_id='note:repeated'", w, snap).Scan(&repeated))
	if repeated != 50 {
		t.Fatal("lost repeated chunks", repeated)
	}
	for term, want := range map[string]string{"DEMO": ids[0], "授权撤销": ids[1], "MEM-05": ids[1], "/api/memory/v1/context": ids[1], "note:a": ids[1], "#17": ids[2]} {
		hits, err := q.SearchMemory(ctx, w, snap, ids, term, 10)
		check(t, err)
		if len(hits) == 0 || hits[0].DocumentID != want {
			t.Errorf("%s: %v", term, hits)
		}
	}
	var times []time.Duration
	var order []string
	for range 20 {
		start := time.Now()
		results, e := q.SearchMemory(ctx, w, snap, ids, "variety", 10)
		check(t, e)
		times = append(times, time.Since(start))
		if len(results) != 3 || results[0].DocumentID != "note:long" || results[1].DocumentID != "note:long" || results[2].DocumentID != "note:short" {
			t.Fatal("expected 2 long plus 1 short, got", len(results))
		}
		now := []string{results[0].ID, results[1].ID, results[2].ID}
		if order != nil && !slices.Equal(order, now) {
			t.Fatal("unstable rank")
		}
		order = now
	}
	slices.Sort(times)
	t.Logf("DIVERSITY p95=%s", times[18])
	filtered, e := q.SearchMemory(ctx, w, snap, []string{"note:short"}, "variety", 10)
	check(t, e)
	if len(filtered) != 1 || filtered[0].DocumentID != "note:short" {
		t.Fatal("access filtering")
	}
	absent, e := q.SearchMemory(ctx, w, uuid.New(), ids, "variety", 10)
	check(t, e)
	if len(absent) != 0 {
		t.Fatal("cross snapshot")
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
