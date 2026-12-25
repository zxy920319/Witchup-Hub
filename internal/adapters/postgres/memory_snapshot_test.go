package postgres

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/zxy920319/WuMode-Hub/internal/core/knowledge"
	"github.com/zxy920319/WuMode-Hub/migrations"
)

func TestMemoryPublication(t *testing.T) {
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
	a, b := strings.Repeat("a", 40), strings.Repeat("b", 40)
	doc := knowledge.Document{ID: "project:" + p.String(), Path: "demo.md", Type: "project", Title: "Demo", Scope: "project", ProjectID: p.String(), Markdown: "# Demo", Body: "# Demo", BodyLine: 1}
	project := knowledge.Project{ID: p.String(), Slug: "demo"}
	corpus := &knowledge.Corpus{Registry: &knowledge.Registry{Projects: map[string]knowledge.Project{project.ID: project}}, Commit: a, Documents: map[string]knowledge.Document{doc.ID: doc}, Blobs: map[string]string{doc.Path: a}}
	hidden := func() {
		t.Helper()
		if _, err := index.Active(ctx); !errors.Is(err, ErrMemoryUnavailable) {
			t.Fatal(err)
		}
	}
	hidden()
	first, err := index.Target(ctx, a)
	check(t, err)
	id, err := index.Publish(ctx, first, corpus)
	check(t, err)
	again, err := index.Publish(ctx, first, corpus)
	check(t, err)
	if id != again {
		t.Fatal("unstable snapshot")
	}
	second, err := index.Target(ctx, b)
	check(t, err)
	hidden()
	if _, err = index.Publish(ctx, first, corpus); err != ErrSuperseded {
		t.Fatal(err)
	}
	corpus.Commit = b
	project.Includes = []string{"note:missing"}
	corpus.Registry.Projects[p.String()] = project
	if _, err = index.Publish(ctx, second, corpus); err == nil {
		t.Fatal("broken references published")
	}
	hidden()
	var count int
	check(t, pool.QueryRow(ctx, "SELECT count(*) FROM memory_snapshots").Scan(&count))
	if count != 1 {
		t.Fatal("partial candidate", count)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err = index.Publish(canceled, second, corpus); err == nil {
		t.Fatal("canceled")
	}
	project.Includes = nil
	corpus.Registry.Projects[p.String()] = project
	next, err := index.Publish(ctx, second, corpus)
	check(t, err)
	active, err := index.Active(ctx)
	check(t, err)
	if active.ID != next || next == id || active.CommitSha != b {
		t.Fatal("wrong version")
	}
	// Simulate an interrupted bulk loader which silently drops a chunk.
	_, err = pool.Exec(ctx, `CREATE FUNCTION skip_chunk() RETURNS trigger LANGUAGE plpgsql AS $$BEGIN RETURN NULL;END;$$;
 CREATE TRIGGER skip_chunk BEFORE INSERT ON memory_chunks FOR EACH ROW EXECUTE FUNCTION skip_chunk()`)
	check(t, err)
	if _, err = index.Publish(ctx, second, corpus); err != ErrMemoryUnavailable {
		t.Fatal("count mismatch", err)
	}
	_, err = pool.Exec(ctx, "DROP TRIGGER skip_chunk ON memory_chunks")
	check(t, err)
	// A second transaction advances the target after a worker starts writing.
	conn, err := pool.Acquire(ctx)
	check(t, err)
	defer conn.Release()
	_, err = conn.Exec(ctx, "SELECT pg_advisory_lock(715008)")
	check(t, err)
	defer conn.Exec(ctx, "SELECT pg_advisory_unlock(715008)")
	_, err = pool.Exec(ctx, `CREATE FUNCTION hold_chunk() RETURNS trigger LANGUAGE plpgsql AS $$BEGIN PERFORM pg_advisory_xact_lock(715008);RETURN NEW;END;$$;
 CREATE TRIGGER hold_chunk BEFORE INSERT ON memory_chunks FOR EACH ROW EXECUTE FUNCTION hold_chunk()`)
	check(t, err)
	result := make(chan error, 1)
	go func() { _, e := index.Publish(ctx, second, corpus); result <- e }()
	for {
		var waiting bool
		check(t, conn.QueryRow(ctx, "SELECT EXISTS(SELECT FROM pg_locks WHERE locktype='advisory' AND objid=715008 AND NOT granted)").Scan(&waiting))
		if waiting {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	_, err = index.Target(ctx, a)
	check(t, err)
	_, err = conn.Exec(ctx, "SELECT pg_advisory_unlock(715008)")
	check(t, err)
	if err = <-result; err != ErrSuperseded {
		t.Fatal("stale worker", err)
	}
	hidden()
}
