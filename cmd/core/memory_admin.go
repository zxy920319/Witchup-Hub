package main

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/zxy920319/WuMode-Hub/internal/compat"
	"os"
	"time"

	"github.com/zxy920319/WuMode-Hub/internal/adapters/githubapp"
	"github.com/zxy920319/WuMode-Hub/internal/core/knowledge"
)

// Local service administration only. Requires the owner database and GitHub
// installation configuration. Never exposed as an Agent read operation.
func memoryAdmin(parent context.Context, action string) error {
	ctx, cancel := context.WithTimeout(parent, 10*time.Minute)
	defer cancel()
	store, err := ownerStore(ctx)
	if err != nil {
		return err
	}
	defer store.Pool.Close()
	app, err := configuredApp(compat.Getenv("WUMODE_GITHUB_APP_FILE"))
	if err != nil {
		return err
	}
	server := ownerServer{store: store, github: app}
	cfg, err := server.configureLibrary()
	if err != nil || cfg == nil {
		return githubapp.ErrInvalid
	}
	index := store.MemoryIndex(cfg.RepositoryID, cfg.Branch)
	server.memorySource = cfg
	if server.localMemory != nil {
		if err = server.localAdmin(ctx, action); err != nil {
			return err
		}
	} else if action != "memory-status" {
		if action != "memory-sync" && action != "memory-rebuild" {
			return githubapp.ErrInvalid
		}
		var managed bool
		if err = store.Pool.QueryRow(ctx, "SELECT EXISTS(SELECT FROM memory_local_refs WHERE workspace_id=$1)", store.Workspace).Scan(&managed); err != nil || managed {
			return githubapp.ErrInvalid
		}
		err = index.Sync(ctx, cfg.RepositoryID, cfg.Branch,
			func(ctx context.Context) (string, error) { return app.MemoryTip(ctx, *cfg) },
			func(ctx context.Context, sha string) (knowledge.Manifest, error) {
				return app.OpenMemoryTree(ctx, cfg.RepositoryID, sha)
			},
			action == "memory-rebuild")
		if err != nil {
			return err
		}
	}
	status, err := index.Status(ctx)
	if err != nil {
		return err
	}
	if server.localMemory != nil {
		var local struct {
			Baseline, Head string
			Writable       bool
		}
		if e := store.Pool.QueryRow(ctx, "SELECT baseline,head,writable FROM memory_local_refs WHERE workspace_id=$1", store.Workspace).Scan(&local.Baseline, &local.Head, &local.Writable); e != nil && !errors.Is(e, pgx.ErrNoRows) {
			return e
		}
		return json.NewEncoder(os.Stdout).Encode(map[string]any{"Local": local, "Index": status})
	}
	return json.NewEncoder(os.Stdout).Encode(status)
}

func memoryBudget(parent context.Context, commit string) error {
	ctx, cancel := context.WithTimeout(parent, time.Minute)
	defer cancel()
	app, err := configuredApp(compat.Getenv("WUMODE_GITHUB_APP_FILE"))
	if err != nil {
		return err
	}
	server := ownerServer{github: app}
	cfg, err := server.configureLibrary()
	if err != nil || cfg == nil {
		return githubapp.ErrInvalid
	}
	if commit == "" {
		if server.localMemory != nil {
			commit, err = server.localMemory.Head(ctx)
		} else {
			commit, err = app.MemoryTip(ctx, *cfg)
		}
		if err != nil {
			return err
		}
	}
	var tree knowledge.Manifest
	if server.localMemory != nil {
		tree, err = server.localMemory.Tree(ctx, commit)
	} else {
		tree, err = app.OpenMemoryTree(ctx, cfg.RepositoryID, commit)
	}
	if err != nil {
		return err
	}
	sized, ok := tree.(knowledge.SizedManifest)
	if !ok {
		return githubapp.ErrInvalid
	}
	report, err := knowledge.MeasureInput(sized)
	if err != nil && !errors.Is(err, knowledge.ErrCorpusBudget) {
		return err
	}
	if e := json.NewEncoder(os.Stdout).Encode(report); e != nil {
		return e
	}
	return err
}
