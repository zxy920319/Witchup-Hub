package postgres

import (
	"context"
	"crypto/sha1"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/zxy920319/WuMode-Hub/internal/core/knowledge"
	"github.com/zxy920319/WuMode-Hub/migrations"
	"strings"
	"testing"
)

type syncFiles struct {
	pin   string
	files map[string]string
	reads int
}

func (t *syncFiles) BlobSize(name string) (int64, bool) {
	v, ok := t.files[name]
	return int64(len(v)), ok
}
func (t *syncFiles) Commit() string { return t.pin }
func (t *syncFiles) Paths() []string {
	var paths []string
	for name := range t.files {
		paths = append(paths, name)
	}
	return paths
}
func (t *syncFiles) BlobID(name string) (string, bool) {
	b, ok := t.files[name]
	return fmt.Sprintf("%x", sha1.Sum([]byte(fmt.Sprintf("blob %d\x00%s", len(b), b)))), ok
}
func (t *syncFiles) Read(_ context.Context, name string, _ int64) ([]byte, error) {
	t.reads++
	return []byte(t.files[name]), nil
}

func TestMemorySync(t *testing.T) {
	ctx, db := isolatedPool(t)
	pool := stdlib.OpenDBFromPool(db)
	defer pool.Close()
	m, err := migrations.Provider(pool)
	check(t, err)
	_, err = m.Up(ctx)
	check(t, err)
	w, p := uuid.New(), uuid.New()
	q := New(db)
	check(t, q.CreateWorkspace(ctx, w))
	_, err = q.CreateProject(ctx, CreateProjectParams{WorkspaceID: w, ID: p, ProjectKey: "DEMO", Name: "Demo", DefaultTicketType: "general"})
	check(t, err)
	index := (Owners{Pool: db, Workspace: w}).MemoryIndex(42, "main")
	const root = "data/projects/demo/"
	files := &syncFiles{pin: strings.Repeat("a", 40), files: map[string]string{
		"registry/projects.yaml": "projects: [{slug: demo, project_id: " + p.String() + "}]",
		"registry/spaces.yaml":   "spaces: []",
		root + "project.md": fmt.Sprintf(`---
id: project:%s
type: project
project_id: %s
scope: project
schema_version: '1.0'
title: Demo
revision: 1
updated_at: '2026-01-02T00:00:00Z'
source: {system: git, ref: demo}
---
# Demo`, p, p),
		root + "a.md": "old\n# Deleted\nsecret", root + "b.md": "moved", root + "c.md": "removed",
	}}
	sync := func(full bool) error {
		files.reads = 0
		return index.Sync(ctx, 42, "main", func(context.Context) (string, error) { return files.pin, nil }, func(context.Context, string) (knowledge.Manifest, error) { return files, nil }, full)
	}
	check(t, sync(false))
	check(t, sync(false))
	if files.reads != 2 {
		t.Fatal("unchanged commit should only fetch registries", files.reads)
	}
	files.pin = strings.Repeat("b", 40)
	files.files[root+"a.md"] = "updated"
	files.files[root+"moved.md"] = files.files[root+"b.md"]
	delete(files.files, root+"b.md")
	delete(files.files, root+"c.md")
	files.files[root+"new.md"] = "added"
	check(t, sync(false))
	if files.reads != 4 {
		t.Fatal("expected registry pair and two changed blobs", files.reads)
	}
	inspect := func() string {
		snap, err := index.Active(ctx)
		check(t, err)
		var data string
		check(t, db.QueryRow(ctx, `SELECT string_agg(d.path||c.chunk_id||c.body,',' ORDER BY c.chunk_id) FROM memory_documents d JOIN memory_chunks c USING(workspace_id,snapshot_id,document_id) WHERE d.snapshot_id=$1`, snap.ID).Scan(&data))
		return data
	}
	result := inspect()
	if strings.Contains(result, "secret") || strings.Contains(result, "removed") || !strings.Contains(result, "moved.md") {
		t.Fatal("stale")
	}
	check(t, sync(true))
	if result != inspect() || files.reads != len(files.files) {
		t.Fatal("rebuild differs")
	}
	files.pin = strings.Repeat("e", 40)
	files.files["data/projects/second/extra.md"] = strings.Repeat("x", 16<<20)
	files.files["data/spaces/shared/index.md"] = "excluded"
	before, e := knowledge.MeasureInput(files)
	check(t, e)
	name := root + "extra.md"
	files.files[name] = strings.Repeat("y", int(knowledge.CorpusLimit-before.Total))
	limit, e := knowledge.MeasureInput(files)
	check(t, e)
	if limit.Total != knowledge.CorpusLimit || limit.ByArea["spaces/shared"] != 0 {
		t.Fatal(limit.Total)
	}
	files.files[name] += "z"
	report, e := knowledge.MeasureInput(files)
	if !errors.Is(e, knowledge.ErrCorpusBudget) || report.Total != knowledge.CorpusLimit+1 || !report.Files[len(report.Files)-1].OverLimit || report.ByArea["projects/demo"] >= knowledge.CorpusLimit || report.ByArea["projects/second"] >= knowledge.CorpusLimit {
		t.Fatal("budget boundary")
	}
	if !errors.Is(sync(false), knowledge.ErrCorpusBudget) || files.reads != 0 {
		t.Fatal("expected metadata-only rejection")
	}
	failed, e := index.Status(ctx)
	check(t, e)
	if failed.Reason != "input_budget" || failed.Active == failed.Target {
		t.Fatal(failed)
	}
	if _, e = index.Active(ctx); e != ErrMemoryUnavailable {
		t.Fatal("stale snapshot available")
	}
	delete(files.files, name)
	delete(files.files, "data/projects/second/extra.md")
	delete(files.files, "data/spaces/shared/index.md")
	files.pin = strings.Repeat("c", 40)
	files.files["registry/spaces.yaml"] = "invalid"
	if sync(false) == nil {
		t.Fatal("invalid registry")
	}
	status, err := index.Status(ctx)
	check(t, err)
	if status.Status != "failed" || status.Reason != "corpus" {
		t.Fatal(status)
	}
	if _, err = index.Active(ctx); err != ErrMemoryUnavailable {
		t.Fatal(err)
	}
	files.pin = strings.Repeat("d", 40)
	files.files["registry/spaces.yaml"] = "spaces: []\n"
	check(t, sync(false))
	if result != inspect() || files.reads != len(files.files) {
		t.Fatal("registry change")
	}
}
