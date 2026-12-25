package postgres

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/zxy920319/WuMode-Hub/migrations"
)

func TestMemoryMigration(t *testing.T) {
	ctx, db := isolatedPool(t)
	pool := stdlib.OpenDBFromPool(db)
	defer pool.Close()
	m, err := migrations.Provider(pool)
	check(t, err)
	_, err = m.UpTo(ctx, 45)
	check(t, err)
	q := New(db)
	w, other, source, snapshot := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	check(t, q.CreateWorkspace(ctx, w))
	check(t, q.CreateWorkspace(ctx, other))
	run := func(query string, args ...any) { t.Helper(); _, err := db.Exec(ctx, query, args...); check(t, err) }
	run("INSERT INTO memory_sources VALUES ($1,$2,42,'main')", w, source)
	const add = "INSERT INTO memory_snapshots(workspace_id,source_id,id,commit_sha,config_digest,config) VALUES ($1,$2,$3,repeat('a',40),repeat('b',64),'{}')"
	_, err = db.Exec(ctx, add, other, source, snapshot)
	expectState(t, err, "23503")
	run(add, w, source, snapshot)
	run("INSERT INTO memory_source_state VALUES ($1,$2,1,repeat('a',40),repeat('b',64),$3)", w, source, snapshot)
	key := MemoryActiveSnapshotParams{WorkspaceID: w, SourceID: source}
	verifyHidden := func() {
		t.Helper()
		if _, err := q.MemoryActiveSnapshot(ctx, key); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatal("not fail closed", err)
		}
	}
	verifyHidden()
	run("INSERT INTO memory_spaces VALUES ($1,$2,'demo','Demo','')", w, snapshot)
	const doc = "INSERT INTO memory_documents(workspace_id,snapshot_id,document_id,scope,space_id,kind,title,path,metadata,markdown,blob_sha,content_hash) VALUES ($1,$2,'note:x','space','demo','note','X','demo.md','{}','# X','blob','hash')"
	run(doc, w, snapshot)
	_, err = db.Exec(ctx, doc, w, snapshot)
	expectState(t, err, "23505")
	for _, name := range []string{"ONE", "TWO"} {
		p := uuid.New()
		_, err = q.CreateProject(ctx, CreateProjectParams{WorkspaceID: w, ID: p, ProjectKey: name, Name: name, DefaultTicketType: "general"})
		check(t, err)
		run("INSERT INTO memory_projects VALUES ($1,$2,$3,$4,'{}')", w, snapshot, p, name)
		run("INSERT INTO memory_memberships VALUES ($1,$2,$3,'demo')", w, snapshot, p)
	}
	run("UPDATE memory_snapshots SET completed_at=now(),document_count=1")
	got, err := q.MemoryActiveSnapshot(ctx, key)
	check(t, err)
	if got.ID != snapshot {
		t.Fatal(got)
	}
	run("UPDATE memory_source_state SET target_commit=repeat('c',40)")
	verifyHidden()
	run("UPDATE memory_source_state SET active_snapshot=NULL")
	run("DELETE FROM memory_snapshots")
	for _, table := range []string{"memory_documents", "memory_memberships", "memory_spaces", "memory_projects"} {
		var count int
		check(t, db.QueryRow(ctx, "SELECT count(*) FROM "+table).Scan(&count))
		if count != 0 {
			t.Fatal(table)
		}
	}
	_, err = m.DownTo(ctx, 44)
	check(t, err)
	_, err = m.UpTo(ctx, 45)
	check(t, err)
	var count int
	check(t, db.QueryRow(ctx, "SELECT count(*) FROM projects WHERE workspace_id=$1", w).Scan(&count))
	if count != 2 {
		t.Fatal("project data changed")
	}
}
