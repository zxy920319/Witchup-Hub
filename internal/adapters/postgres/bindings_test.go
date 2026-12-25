package postgres

import (
	"context"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zxy920319/WuMode-Hub/internal/core/repository"
	"testing"
)

func testBindings(t *testing.T, ctx context.Context, pool *pgxpool.Pool, w, p uuid.UUID) {
	q := New(pool)
	if _, err := q.CurrentBinding(ctx, w, p); err != repository.ErrUnbound {
		t.Fatal(err)
	}
	remote := repository.Remote{ID: 123, FullName: "example/original"}
	bind := func(rev uint64, r repository.Remote, branch string) (repository.Binding, error) {
		return BindRepository(ctx, pool, w, p, rev, r, r.URL(), branch, "merge")
	}
	b, err := bind(0, remote, "main")
	check(t, err)
	if _, err = q.CurrentBinding(ctx, uuid.New(), p); err != repository.ErrUnbound {
		t.Fatal(err)
	}
	again, err := bind(1, remote, "main")
	check(t, err)
	if again != b {
		t.Fatal("no-op revised binding")
	}
	replacement := remote
	replacement.ID++
	if _, err = bind(1, replacement, "main"); err != repository.ErrMismatch {
		t.Fatal(err)
	}
	remote.FullName = "example/renamed"
	renamed, err := bind(1, remote, "main")
	check(t, err)
	if renamed.Revision != 2 || b.ID != renamed.ID || renamed.Remote != remote {
		t.Fatal(renamed)
	}
	if _, err = bind(1, remote, "stale"); err != repository.ErrChanged {
		t.Fatal(err)
	}
	results := make(chan error, 2)
	for _, name := range []string{"release", "next"} {
		go func() { _, err := bind(2, remote, name); results <- err }()
	}
	a, c := <-results, <-results
	if !(a == nil && c == repository.ErrChanged || c == nil && a == repository.ErrChanged) {
		t.Fatal(a, c)
	}
	current, err := q.CurrentBinding(ctx, w, p)
	check(t, err)
	if current.Revision != 3 || current.Branch == "main" {
		t.Fatal(current)
	}
	_, err = pool.Exec(ctx, "UPDATE repository_bindings SET canonical_branch='wrong' WHERE project_id=$1", p)
	expectState(t, err, "23514")
}
