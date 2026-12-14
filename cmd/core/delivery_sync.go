package main

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/zxy920319/witchup/internal/adapters/githubapp"
	"github.com/zxy920319/witchup/internal/core/repository"
	"io"
	"log/slog"
	"net/http"
	"time"
)

// Only opt-in projects are reconciled. A failed pass never advances the cursor.
func (s *ownerServer) syncProject(ctx context.Context, id uuid.UUID) error {
	pool, ws := s.store.Pool, s.store.Workspace
	var enabled bool
	if err := pool.QueryRow(ctx, "SELECT NOT archived FROM projects WHERE workspace_id=$1 AND id=$2", ws, id).Scan(&enabled); err != nil || !enabled {
		return pgx.ErrNoRows
	}
	rows, err := pool.Query(ctx, `SELECT i.delivery_id,i.github_id,i.full_name,i.pr FROM delivery_inbox i
 JOIN (SELECT github_id FROM active_repository_bindings WHERE workspace_id=$1 AND project_id=$2 ORDER BY revision DESC LIMIT 1)b ON b.github_id=i.github_id
 WHERE i.workspace_id=$1 AND i.completed_at IS NULL ORDER BY i.received_at LIMIT 20`, ws, id)
	if err != nil {
		return err
	}
	type item struct {
		ID   uuid.UUID
		Repo int64
		Name string
		PR   int64
	}
	entries, err := pgx.CollectRows(rows, pgx.RowToStructByPos[item])
	if err != nil {
		return err
	}
	for _, i := range entries {
		src := githubapp.PRSource{Remote: repository.Remote{ID: i.Repo, FullName: i.Name}, Number: i.PR}
		if err = s.ingest(ctx, i.ID, src, s.github.ReadPull); err != nil {
			return err
		}
	}
	return s.reconcile(ctx, panelCommand{Project: id, ID: uuid.New()})
}
func (s *ownerServer) followMerges(ctx context.Context, id uuid.UUID) {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for {
		task, cancel := context.WithTimeout(ctx, 2*time.Minute)
		err := s.syncProject(task, id)
		cancel()
		if err != nil && ctx.Err() == nil {
			slog.Warn("GitHub sync incomplete; retained previous cursor")
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
func (s *ownerServer) githubEvent(w http.ResponseWriter, r *http.Request) {
	if len(s.hookKey) < 32 || r.Method != "POST" || !single(r, "X-GitHub-Event", "pull_request") || len(r.Header.Values("X-Hub-Signature-256")) != 1 {
		w.WriteHeader(403)
		return
	}
	delivery, e := uuid.Parse(r.Header.Get("X-GitHub-Delivery"))
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 2<<20))
	if err != nil || e != nil || delivery == uuid.Nil {
		w.WriteHeader(400)
		return
	}
	src, err := githubapp.SignedPull(s.hookKey, body, r.Header.Get("X-Hub-Signature-256"))
	if err != nil {
		w.WriteHeader(403)
		return
	}
	if err = s.ingest(r.Context(), delivery, src, s.github.ReadPull); err != nil {
		w.WriteHeader(503)
		return
	}
	w.WriteHeader(204)
}

type readPR func(context.Context, githubapp.PRSource) (githubapp.Pull, error)

func (s *ownerServer) ingest(ctx context.Context, delivery uuid.UUID, src githubapp.PRSource, read readPR) error {
	pool, ws := s.store.Pool, s.store.Workspace
	var done bool
	err := pool.QueryRow(ctx, `INSERT INTO delivery_inbox AS i(workspace_id,delivery_id,github_id,pr,full_name,outcome)
 VALUES($1,$2,$3,$4,$5,'received') ON CONFLICT(workspace_id,delivery_id) DO UPDATE SET delivery_id=excluded.delivery_id
 WHERE (i.github_id,i.pr)=(excluded.github_id,excluded.pr) RETURNING completed_at IS NOT NULL`, ws, delivery, src.Remote.ID, src.Number, src.Remote.FullName).Scan(&done)
	if err != nil || done {
		return err
	}
	var project uuid.UUID
	err = pool.QueryRow(ctx, `SELECT project_id FROM (SELECT DISTINCT ON (b.project_id) b.project_id,b.github_id
 FROM active_repository_bindings b JOIN projects p ON p.workspace_id=b.workspace_id AND p.id=b.project_id
 WHERE b.workspace_id=$1 AND NOT p.archived ORDER BY b.project_id,b.revision DESC) latest
 WHERE github_id=$2 AND (SELECT count(*) FROM (SELECT DISTINCT ON (project_id) github_id FROM active_repository_bindings WHERE workspace_id=$1 ORDER BY project_id,revision DESC) b WHERE b.github_id=$2)=1`, ws, src.Remote.ID).Scan(&project)
	if errors.Is(err, pgx.ErrNoRows) {
		_, err = pool.Exec(ctx, "UPDATE delivery_inbox SET outcome='unmapped' WHERE workspace_id=$1 AND delivery_id=$2 AND completed_at IS NULL", ws, delivery)
		return err
	}
	if err != nil {
		return err
	}
	cmd := panelCommand{Action: "import", Body: src.URL(), Project: project, ID: delivery}
	err = s.importChange(ctx, uuid.Nil, cmd, func(ctx context.Context, chosen githubapp.PRSource) (githubapp.Pull, error) {
		if chosen.Remote.ID != src.Remote.ID {
			return githubapp.Pull{}, githubapp.ErrInvalid
		}
		return read(ctx, chosen)
	})
	if err != nil {
		_, _ = pool.Exec(ctx, "UPDATE delivery_inbox SET outcome='retry' WHERE workspace_id=$1 AND delivery_id=$2 AND completed_at IS NULL", ws, delivery)
		return err
	}
	_, err = pool.Exec(ctx, "UPDATE delivery_inbox SET project_id=$3,outcome='processed',completed_at=clock_timestamp() WHERE workspace_id=$1 AND delivery_id=$2 AND completed_at IS NULL", ws, delivery, project)
	return err
}

func (s *ownerServer) reconcile(ctx context.Context, c panelCommand) error {
	pool, ws := s.store.Pool, s.store.Workspace
	var rev int64
	var remote repository.Remote
	if err := pool.QueryRow(ctx, activeBinding, ws, c.Project).Scan(&rev, &remote.ID, &remote.FullName); err != nil {
		return err
	}
	if s.github != nil && s.github.Selected(remote.ID) {
		current, e := s.github.Lookup(ctx, remote.ID)
		if e != nil {
			return e
		}
		remote.FullName = current.FullName
	}
	start := time.Now().UTC()
	var since time.Time
	// A new connection does not authorize an unbounded history import.
	if err := pool.QueryRow(ctx, `SELECT coalesce((SELECT cursor_at FROM delivery_sync WHERE workspace_id=$1 AND project_id=$2 AND revision=$3),recorded_at)
 FROM active_repository_bindings WHERE workspace_id=$1 AND project_id=$2 AND revision=$3`, ws, c.Project, rev).Scan(&since); err != nil {
		return err
	}
	err := s.github.Recent(ctx, remote, since.Add(-10*time.Minute), func(src githubapp.PRSource) error {
		return s.importChange(ctx, uuid.Nil, panelCommand{Action: "import", Project: c.Project, ID: uuid.NewSHA1(c.ID, []byte(src.URL())), Body: src.URL()}, func(ctx context.Context, chosen githubapp.PRSource) (githubapp.Pull, error) {
			if chosen.Remote.ID != src.Remote.ID {
				return githubapp.Pull{}, githubapp.ErrInvalid
			}
			return s.github.ReadPull(ctx, chosen)
		})
	})
	if err != nil {
		return err
	}
	_, err = pool.Exec(ctx, `INSERT INTO delivery_sync AS s(workspace_id,project_id,revision,cursor_at) VALUES($1,$2,$3,$4)
 ON CONFLICT(workspace_id,project_id,revision) DO UPDATE SET cursor_at=greatest(s.cursor_at,excluded.cursor_at),success_at=clock_timestamp()`, ws, c.Project, rev, start)
	return err
}
