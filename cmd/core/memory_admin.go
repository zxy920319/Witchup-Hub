package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"time"

	"github.com/zxy920319/witchup/internal/adapters/githubapp"
	"github.com/zxy920319/witchup/internal/core/knowledge"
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
	app, err := configuredApp(os.Getenv("WITCHUP_GITHUB_APP_FILE"))
	if err != nil {
		return err
	}
	cfg, err := configuredMemory(app, os.Getenv("WITCHUP_MEMORY_REPOSITORY_ID"), os.Getenv("WITCHUP_MEMORY_BRANCH"))
	if err != nil || cfg == nil {
		return githubapp.ErrInvalid
	}
	index := store.MemoryIndex(cfg.RepositoryID, cfg.Branch)
	if action != "memory-status" {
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
	return json.NewEncoder(os.Stdout).Encode(status)
}

func memoryBudget(parent context.Context, commit string) error {
	ctx, cancel := context.WithTimeout(parent, time.Minute)
	defer cancel()
	app, err := configuredApp(os.Getenv("WITCHUP_GITHUB_APP_FILE"))
	if err != nil {
		return err
	}
	cfg, err := configuredMemory(app, os.Getenv("WITCHUP_MEMORY_REPOSITORY_ID"), os.Getenv("WITCHUP_MEMORY_BRANCH"))
	if err != nil || cfg == nil {
		return githubapp.ErrInvalid
	}
	if commit == "" {
		commit, err = app.MemoryTip(ctx, *cfg)
		if err != nil {
			return err
		}
	}
	tree, err := app.OpenMemoryTree(ctx, cfg.RepositoryID, commit)
	if err != nil {
		return err
	}
	report, err := knowledge.MeasureInput(tree)
	if err != nil && !errors.Is(err, knowledge.ErrCorpusBudget) {
		return err
	}
	if e := json.NewEncoder(os.Stdout).Encode(report); e != nil {
		return e
	}
	return err
}
