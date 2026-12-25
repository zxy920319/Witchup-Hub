package postgres

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zxy920319/WuMode-Hub/internal/core/repository"
)

func (q *Queries) CurrentBinding(ctx context.Context, w, p uuid.UUID) (repository.Binding, error) {
	var b repository.Binding
	var id uuid.UUID
	err := q.db.QueryRow(ctx, `SELECT binding_id,revision,github_id,full_name,canonical_branch,merge_method
 FROM active_repository_bindings WHERE workspace_id=$1 AND project_id=$2 ORDER BY revision DESC LIMIT 1`, w, p).Scan(&id, &b.Revision, &b.Remote.ID, &b.Remote.FullName, &b.Branch, &b.Method)
	if errors.Is(err, pgx.ErrNoRows) {
		return b, repository.ErrUnbound
	}
	if err != nil {
		return repository.Binding{}, err
	}
	b.ProjectID, b.ID = p.String(), id.String()
	return b, b.Validate()
}

// BindRepository requires prior owner authorization. Resolve metadata before
// entering this transaction. A rename retains identity, never a new repository
// at the same name. The expected revision closes concurrent edit races.
func BindRepository(ctx context.Context, pool *pgxpool.Pool, w, p uuid.UUID, expected uint64, remote repository.Remote, rawURL, branch, method string) (repository.Binding, error) {
	if err := remote.CheckURL(rawURL); err != nil {
		return repository.Binding{}, err
	}
	b := repository.Binding{ProjectID: p.String(), ID: uuid.NewString(), Remote: remote, Branch: branch, Method: method, Revision: expected + 1}
	if err := b.Validate(); err != nil {
		return repository.Binding{}, err
	}
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var project uuid.UUID
		if err := tx.QueryRow(ctx, "SELECT id FROM projects WHERE workspace_id=$1 AND id=$2 AND NOT archived FOR UPDATE", w, p).Scan(&project); err != nil {
			return err
		}
		old, err := New(tx).CurrentBinding(ctx, w, p)
		if err != nil && !errors.Is(err, repository.ErrUnbound) {
			return err
		}
		if expected != old.Revision {
			return repository.ErrChanged
		}
		if old.Revision != 0 {
			if old.Remote.ID != remote.ID {
				return repository.ErrMismatch
			}
			b.ID = old.ID
			if old.Remote == remote && old.Branch == branch && old.Method == method {
				b = old
				return nil
			}
		}
		_, err = tx.Exec(ctx, `INSERT INTO repository_bindings(workspace_id,project_id,binding_id,revision,github_id,full_name,canonical_branch,merge_method)
 VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, w, p, uuid.MustParse(b.ID), b.Revision, remote.ID, remote.FullName, branch, method)
		return err
	})
	if err != nil {
		return repository.Binding{}, err
	}
	return b, nil
}
