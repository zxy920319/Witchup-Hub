package main

import (
	"context"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	db "github.com/zxy920319/witchup/internal/adapters/postgres"
	"github.com/zxy920319/witchup/internal/core/repository"
	"net/url"
	"regexp"
	"strings"
	"unicode"
)

type repoSetting struct {
	URL, Branch string
	Version     int64
}

var gitSSH = regexp.MustCompile("^[A-Za-z0-9._-]+@[A-Za-z0-9.-]+:[^?#]+$")

func validRemote(raw string) bool {
	if raw == "" {
		return true
	}
	if len(raw) > 2048 || strings.IndexFunc(raw, func(r rune) bool { return unicode.IsControl(r) || unicode.IsSpace(r) }) >= 0 || strings.ContainsAny(raw, "?#\\") {
		return false
	}
	if gitSSH.MatchString(raw) {
		return true
	}
	u, e := url.Parse(raw)
	if e != nil || u.Opaque != "" || u.Path == "" || u.Path == "/" {
		return false
	}
	if u.User != nil {
		if _, ok := u.User.Password(); ok || u.Scheme != "ssh" {
			return false
		}
	}
	switch u.Scheme {
	case "https", "http", "git", "ssh":
		return u.Hostname() != ""
	case "file":
		return strings.HasPrefix(u.Path, "/")
	}
	return false
}
func appendSetting(ctx context.Context, tx pgx.Tx, ws, p, actor uuid.UUID, old int64, address, branch string, binding *int64) error {
	_, err := tx.Exec(ctx, `INSERT INTO project_repository_settings(workspace_id,project_id,actor_id,version,canonical_url,integration_branch,binding_revision)
 VALUES($1,$2,$3,$4,$5,$6,$7)`, ws, p, actor, old+1, address, branch, binding)
	return err
}
func saveSetting(ctx context.Context, tx pgx.Tx, ws, actor uuid.UUID, c panelCommand) error {
	if c.Repository == nil {
		return nil
	}
	wanted := *c.Repository
	if !validRemote(wanted.URL) || !repository.ValidBranch(wanted.Branch) {
		return db.ErrInvalidCommand
	}
	var old repoSetting
	var binding *int64
	if err := tx.QueryRow(ctx, `SELECT canonical_url,integration_branch,version,binding_revision FROM effective_repositories WHERE workspace_id=$1 AND project_id=$2`, ws, c.Project).Scan(&old.URL, &old.Branch, &old.Version, &binding); err != nil {
		return err
	}
	if old.URL == wanted.URL && old.Branch == wanted.Branch {
		return nil
	}
	if old.Version != wanted.Version {
		return pgx.ErrNoRows
	}
	if old.URL != wanted.URL {
		binding = nil
	}
	if binding != nil && old.Branch != wanted.Branch {
		var rev int64
		err := tx.QueryRow(ctx, `INSERT INTO repository_bindings(workspace_id,project_id,binding_id,revision,github_id,full_name,canonical_branch,merge_method)
 SELECT workspace_id,project_id,binding_id,revision+1,github_id,full_name,$4,merge_method FROM repository_bindings WHERE workspace_id=$1 AND project_id=$2 AND revision=$3 RETURNING revision`, ws, c.Project, *binding, wanted.Branch).Scan(&rev)
		if err != nil {
			return err
		}
		binding = &rev
	}
	return appendSetting(ctx, tx, ws, c.Project, actor, old.Version, wanted.URL, wanted.Branch, binding)
}
