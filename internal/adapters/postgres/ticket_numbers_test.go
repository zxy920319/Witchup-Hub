package postgres

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/zxy920319/WuMode-Hub/migrations"
)

func TestTicketNumbers(t *testing.T) {
	ctx, pool := isolatedPool(t)
	db := stdlib.OpenDBFromPool(pool)
	defer db.Close()
	m, err := migrations.Provider(db)
	check(t, err)
	_, err = m.UpTo(ctx, 50)
	check(t, err)
	w, p, other := uuid.New(), uuid.New(), uuid.New()
	exec := func(query string, args ...any) { t.Helper(); _, err := pool.Exec(ctx, query, args...); check(t, err) }
	exec("INSERT INTO workspaces(id) VALUES($1)", w)
	exec("INSERT INTO projects(workspace_id,id,project_key,name,default_ticket_type) VALUES($1,$2,'HUB','Test','general'),($1,$3,'WA','Other','general')", w, p, other)
	exec("INSERT INTO legacy_imports VALUES($1,now(),repeat('0',64),'{}')", w)
	ids := []uuid.UUID{}
	for i, key := range []string{"HUB-999", "HUB-999", "OLD-042", "bad", "", ""} {
		id := uuid.MustParse(fmt.Sprintf("00000000-0000-4000-8000-%012d", i+1))
		ids = append(ids, id)
		exec("INSERT INTO ticket_work(workspace_id,project_id,id) VALUES($1,$2,$3)", w, p, id)
		day := 2
		if i == 4 {
			day = 1
		}
		body := fmt.Sprintf(`{"project_id":"%s","key":"%s","created_at":"2020-01-%02dT00:00:00Z"}`, p, key, day)
		exec("INSERT INTO legacy_records VALUES($1,'tickets',$2,$3,$4::text::json,encode(sha256(convert_to($4,'UTF8')),'hex'))", w, i, id.String(), body)
	}
	_, err = m.Up(ctx)
	check(t, err)
	exec("SELECT seed_ticket_numbers()")
	assertKey := func(id uuid.UUID, want string) {
		t.Helper()
		var got string
		check(t, pool.QueryRow(ctx, "SELECT ticket_key FROM ticket_numbers WHERE ticket_id=$1", id).Scan(&got))
		if got != want {
			t.Fatalf("got %s, want %s", got, want)
		}
	}
	for i, key := range []string{"HUB-999", "HUB-1001", "OLD-042", "HUB-1002", "HUB-1000", "HUB-1003"} {
		assertKey(ids[i], key)
	}
	if _, err = pool.Exec(ctx, "UPDATE ticket_numbers SET ticket_key='HUB-876' WHERE ticket_id=$1", ids[1]); err == nil {
		t.Fatal("mutable key")
	}
	exec("UPDATE ticket_work SET state='cancelled' WHERE id=$1", ids[1])
	assertKey(ids[1], "HUB-1001")
	if _, err = pool.Exec(ctx, "DELETE FROM ticket_work WHERE id=$1", ids[5]); err == nil {
		t.Fatal("historical deletion should be denied")
	}
	// Model a future physical purge on the isolated fixture only.
	exec("ALTER TABLE ticket_work DISABLE TRIGGER protect_ticket_work")
	exec("DELETE FROM ticket_work WHERE id=$1", ids[5])
	exec("ALTER TABLE ticket_work ENABLE TRIGGER protect_ticket_work")
	assertKey(ids[5], "HUB-1003")
	const insert = "INSERT INTO ticket_work(workspace_id,project_id,id) VALUES($1,$2,$3) ON CONFLICT DO NOTHING"
	id := uuid.New()
	exec(insert, w, other, id)
	exec(insert, w, other, id)
	assertKey(id, "WA-001")
	tx, err := pool.Begin(ctx)
	check(t, err)
	_, err = tx.Exec(ctx, insert, w, other, uuid.New())
	check(t, err)
	check(t, tx.Rollback(ctx))
	id = uuid.New()
	exec(insert, w, other, id)
	assertKey(id, "WA-002")
	results := make(chan error, 32)
	for range 32 {
		go func() { _, err := pool.Exec(ctx, insert, w, p, uuid.New()); results <- err }()
	}
	for range 32 {
		check(t, <-results)
	}
	var count int
	check(t, pool.QueryRow(ctx, "SELECT count(DISTINCT ticket_key) FROM ticket_numbers WHERE project_id=$1 AND ticket_key BETWEEN 'HUB-1004' AND 'HUB-1035'", p).Scan(&count))
	if count != 32 {
		t.Fatal(count)
	}
	// Renaming never rewrites reservations or resets the sequence, even on a switch back.
	exec("UPDATE projects SET project_key='MEM' WHERE id=$1", other)
	assertKey(id, "WA-002")
	next := uuid.New()
	exec(insert, w, other, next)
	assertKey(next, "MEM-003")
	exec("UPDATE projects SET project_key='WA' WHERE id=$1", other)
	again := uuid.New()
	exec(insert, w, other, again)
	assertKey(again, "WA-004")
	exec("INSERT INTO ticket_numbers VALUES($1,$2,$3,'OLD-042')", w, other, uuid.New())
	exec("UPDATE projects SET project_key='OLD' WHERE id=$1", other)
	after := uuid.New()
	exec(insert, w, other, after)
	assertKey(after, "OLD-043")
	assertKey(next, "MEM-003")
	if _, err = m.DownTo(ctx, 50); err == nil {
		t.Fatal("lost reservations")
	}
}
