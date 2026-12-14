package main

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/zxy920319/witchup/internal/adapters/githubapp"
	"github.com/zxy920319/witchup/internal/core/repository"
	"io"
	"net/http"
	"time"
)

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
	if err = s.ingest(r.Context(), delivery, src, (*githubapp.App)(nil).ReadPull); err != nil {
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
 FROM repository_bindings b JOIN projects p ON p.workspace_id=b.workspace_id AND p.id=b.project_id
 WHERE b.workspace_id=$1 AND NOT p.archived ORDER BY b.project_id,b.revision DESC) latest
 WHERE github_id=$2 AND (SELECT count(*) FROM (SELECT DISTINCT ON (project_id) github_id FROM repository_bindings WHERE workspace_id=$1 ORDER BY project_id,revision DESC) b WHERE b.github_id=$2)=1`, ws, src.Remote.ID).Scan(&project)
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
	start := time.Now().UTC()
	var since time.Time
	// A new connection does not authorize an unbounded history import.
	if err := pool.QueryRow(ctx, `SELECT coalesce((SELECT cursor_at FROM delivery_sync WHERE workspace_id=$1 AND project_id=$2 AND revision=$3),recorded_at)
 FROM repository_bindings WHERE workspace_id=$1 AND project_id=$2 AND revision=$3`, ws, c.Project, rev).Scan(&since); err != nil {
		return err
	}
	err := githubapp.Recent(ctx, remote, since.Add(-10*time.Minute), func(src githubapp.PRSource) error {
		return s.importChange(ctx, uuid.Nil, panelCommand{Action: "import", Project: c.Project, ID: uuid.NewSHA1(c.ID, []byte(src.URL())), Body: src.URL()}, func(ctx context.Context, chosen githubapp.PRSource) (githubapp.Pull, error) {
			if chosen.Remote.ID != src.Remote.ID {
				return githubapp.Pull{}, githubapp.ErrInvalid
			}
			return (*githubapp.App)(nil).ReadPull(ctx, chosen)
		})
	})
	if err != nil {
		return err
	}
	_, err = pool.Exec(ctx, `INSERT INTO delivery_sync AS s(workspace_id,project_id,revision,cursor_at) VALUES($1,$2,$3,$4)
 ON CONFLICT(workspace_id,project_id,revision) DO UPDATE SET cursor_at=greatest(s.cursor_at,excluded.cursor_at),success_at=clock_timestamp()`, ws, c.Project, rev, start)
	return err
}
