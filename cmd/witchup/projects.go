package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"

	"github.com/google/uuid"
	"github.com/zxy920319/witchup/internal/remote"
)

// projectAccess exposes only routing information verified by live status.
type projectAccess struct {
	Project  uuid.UUID `json:"project_id"`
	Device   uuid.UUID `json:"device_id"`
	Origin   string    `json:"origin"`
	Explicit bool      `json:"use_device_flag"`
	Unified  bool      `json:"unified_device"`
	Create   bool      `json:"project_create"`
}

func projects(dir, native string, out io.Writer, device uuid.UUID, detail bool) error {
	rows := []projectAccess{}
	scan := func(root string, id uuid.UUID) error { return scanProjects(root, native, id, &rows) }
	if err := scan(dir, device); err != nil {
		return err
	}
	if device == uuid.Nil {
		entries, err := os.ReadDir(filepath.Join(dir, "Witchup", "devices"))
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		for _, entry := range entries {
			id, e := uuid.Parse(entry.Name())
			if e == nil && id != uuid.Nil && entry.IsDir() && id.String() == entry.Name() {
				if err := scan(deviceDir(dir, id), id); err != nil {
					return err
				}
			}
		}
	}
	if detail {
		return json.NewEncoder(out).Encode(rows)
	}
	ids := []uuid.UUID{}
	seen := map[uuid.UUID]bool{}
	for _, row := range rows {
		if !seen[row.Project] {
			ids = append(ids, row.Project)
			seen[row.Project] = true
		}
	}
	return json.NewEncoder(out).Encode(ids)
}

func scanProjects(dir, native string, device uuid.UUID, rows *[]projectAccess) error {
	if dir == "" || native == "" {
		return invalid
	}
	base := filepath.Join(dir, "Witchup", "projects")
	entries, err := os.ReadDir(base)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	seen := map[uuid.UUID]bool{}
	probe := func(path string, expected uuid.UUID) {
		p, err := threadProfile(path, native)
		if err != nil || p.Project == uuid.Nil || expected != uuid.Nil && p.Project != expected || seen[p.Project] {
			return
		}
		if r, e := p.call("status", remote.Request{}); e == nil {
			var c struct {
				Project   uuid.UUID       `json:"project_id"`
				Unified   bool            `json:"unified_device"`
				Workspace map[string]bool `json:"workspace_scopes"`
			}
			if len(r.Context) > 0 && (json.Unmarshal(r.Context, &c) != nil || c.Project != p.Project) {
				return
			}
			if device != uuid.Nil && (device != r.Device || !c.Unified) {
				return
			}
			*rows = append(*rows, projectAccess{p.Project, r.Device, p.Origin, device != uuid.Nil, c.Unified, c.Workspace["project:create"]})
			seen[p.Project] = true
		}
	}
	for _, entry := range entries {
		id, e := uuid.Parse(entry.Name())
		if e == nil && id != uuid.Nil && entry.IsDir() && id.String() == entry.Name() {
			probe(filepath.Join(base, entry.Name()), id)
		}
	}
	// A dedicated directory shadows the default even when it fails validation.
	if p, e := threadProfile(dir, native); e == nil {
		if _, e = os.Stat(filepath.Join(base, p.Project.String())); os.IsNotExist(e) {
			probe(dir, uuid.Nil)
		}
	}
	return nil
}
