package postgres

import (
	"encoding/json"
	"github.com/google/uuid"
	"github.com/zxy920319/WuMode-Hub/internal/remote"
	"testing"
)

func TestHistorySessionPages(t *testing.T) {
	ctx, pool := isolatedPool(t)
	tx, err := pool.Begin(ctx)
	check(t, err)
	defer tx.Rollback(ctx)
	// Synthetic read model with the production key, isolated from grants and session triggers.
	_, err = tx.Exec(ctx, `CREATE TEMP TABLE collaboration_sessions(workspace_id uuid,project_id uuid,id uuid,ended_at timestamptz, PRIMARY KEY(workspace_id,project_id,id)) ON COMMIT DROP`)
	check(t, err)
	w, p := uuid.New(), uuid.New()
	_, err = tx.Exec(ctx, `INSERT INTO collaboration_sessions SELECT $1,$2,gen_random_uuid(),NULL FROM generate_series(1,100000)`, w, p)
	check(t, err)
	q := New(tx)
	req := remote.Request{Project: p, HistoryPage: "sessions"}
	last := ""
	for i := 0; i < 1000; i++ {
		raw, err := q.HistoryPage(ctx, w, req)
		check(t, err)
		var page struct {
			Sessions []struct{ ID string }
			Next     *uuid.UUID `json:"next_after_session"`
		}
		check(t, json.Unmarshal(raw, &page))
		if len(page.Sessions) != 100 || len(raw) > 10000 {
			t.Fatal("unexpected session page", i)
		}
		for _, s := range page.Sessions {
			if s.ID <= last {
				t.Fatal("session order")
			}
			last = s.ID
		}
		if (page.Next == nil) != (i == 999) || page.Next != nil && page.Next.String() != last {
			t.Fatal("unexpected cursor")
		}
		req.AfterSession = page.Next
	}
}
