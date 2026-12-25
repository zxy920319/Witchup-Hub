package main

import (
	"context"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	db "github.com/zxy920319/WuMode-Hub/internal/adapters/postgres"
	"github.com/zxy920319/WuMode-Hub/internal/core/repository"
	"net/url"
	"regexp"
	"strings"
	"unicode"
)

type repoSetting struct {
	URL, Branch       string
	Version           int64
	Aliases, Strategy string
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
func appendSetting(ctx context.Context, tx pgx.Tx, ws, p, actor uuid.UUID, old int64, address, branch string, binding *int64, cfg repoSetting) error {
	_, err := tx.Exec(ctx, `INSERT INTO project_repository_settings(workspace_id,project_id,actor_id,version,canonical_url,integration_branch,binding_revision,aliases,strategy)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`, ws, p, actor, old+1, address, branch, binding, cfg.Aliases, cfg.Strategy)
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
	if err := tx.QueryRow(ctx, `SELECT canonical_url,integration_branch,version,binding_revision,COALESCE((SELECT aliases FROM project_repository_settings m WHERE (m.workspace_id,m.project_id,m.version)=(e.workspace_id,e.project_id,e.version)),''),COALESCE((SELECT strategy FROM project_repository_settings m WHERE (m.workspace_id,m.project_id,m.version)=(e.workspace_id,e.project_id,e.version)),(SELECT merge_method FROM repository_bindings b WHERE (b.workspace_id,b.project_id,b.revision)=(e.workspace_id,e.project_id,e.binding_revision)),'merge') FROM effective_repositories e WHERE workspace_id=$1 AND project_id=$2`, ws, c.Project).Scan(&old.URL, &old.Branch, &old.Version, &binding, &old.Aliases, &old.Strategy); err != nil {
		return err
	}
	if wanted.Strategy == "" {
		wanted.Strategy = old.Strategy
		wanted.Aliases = old.Aliases
	}
	if wanted.Strategy != "merge" && wanted.Strategy != "squash" && wanted.Strategy != "rebase" || len(wanted.Aliases) > 512 {
		return db.ErrInvalidCommand
	}
	if wanted.Aliases != "" {
		seen := map[string]bool{}
		parts := strings.Split(wanted.Aliases, ",")
		for i, part := range parts {
			name := strings.TrimSpace(part)
			key := strings.ToLower(name)
			if name == "" || seen[key] || strings.ContainsAny(name, "\r\n\x00") {
				return db.ErrInvalidCommand
			}
			seen[key] = true
			parts[i] = name
		}
		wanted.Aliases = strings.Join(parts, ", ")
	}
	if old.URL == wanted.URL && old.Branch == wanted.Branch && old.Aliases == wanted.Aliases && old.Strategy == wanted.Strategy {
		return nil
	}
	if old.Version != wanted.Version {
		return pgx.ErrNoRows
	}
	if old.URL != wanted.URL {
		binding = nil
	}
	if binding != nil && (old.Branch != wanted.Branch || old.Strategy != wanted.Strategy) {
		var rev int64
		err := tx.QueryRow(ctx, `INSERT INTO repository_bindings(workspace_id,project_id,binding_id,revision,github_id,full_name,canonical_branch,merge_method)
 SELECT workspace_id,project_id,binding_id,revision+1,github_id,full_name,$4,$5 FROM repository_bindings WHERE workspace_id=$1 AND project_id=$2 AND revision=$3 RETURNING revision`, ws, c.Project, *binding, wanted.Branch, wanted.Strategy).Scan(&rev)
		if err != nil {
			return err
		}
		binding = &rev
	}
	return appendSetting(ctx, tx, ws, c.Project, actor, old.Version, wanted.URL, wanted.Branch, binding, wanted)
}
