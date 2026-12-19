package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/zxy920319/witchup/internal/remote"
)

// projectAccess exposes only routing information verified by live status.
type projectAccess struct {
	Manager  uuid.UUID `json:"managed_by,omitzero"`
	Project  uuid.UUID `json:"project_id"`
	Device   uuid.UUID `json:"device_id"`
	Origin   string    `json:"origin"`
	Explicit bool      `json:"use_device_flag"`
	Unified  bool      `json:"unified_device"`
	Create   bool      `json:"project_create"`
}

type projectProbe struct {
	path, root       string
	pending          bool
	device, expected uuid.UUID
	access           projectAccess
	failure          string
}

func projects(dir, native string, out io.Writer, device uuid.UUID, mode string) error {
	return discoverProjects(dir, native, out, device, mode, mode == "--access")
}
func discoverProjects(dir, native string, out io.Writer, device uuid.UUID, mode string, pickup bool) error {
	if dir == "" || native == "" {
		return invalid
	}
	probes := []projectProbe{}
	scan := func(root string, id uuid.UUID) error {
		base := filepath.Join(root, "Witchup", "projects")
		entries, err := os.ReadDir(base)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		add := func(path string, expected uuid.UUID) {
			for _, candidate := range []string{profilePath(path, native), devicePath(path)} {
				if _, err := os.Stat(candidate); !os.IsNotExist(err) {
					probes = append(probes, projectProbe{path: path, root: root, device: id, expected: expected})
					return
				}
			}
		}
		for _, entry := range entries {
			project, e := uuid.Parse(entry.Name())
			if e == nil && project != uuid.Nil && entry.IsDir() && project.String() == entry.Name() {
				add(filepath.Join(base, entry.Name()), project)
			}
		}
		add(root, uuid.Nil)
		return nil
	}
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
	probeProjects(probes, native, 10*time.Second, 4*time.Second)
	if pickup {
		changed := false
		for _, probe := range probes {
			if !probe.pending || probe.failure != "" {
				continue
			}
			hub, err := threadProfile(probe.path, native)
			if err != nil || hub.Project != probe.access.Project || hub.Origin != probe.access.Origin {
				continue
			}
			if err = hub.syncAccess(probe.root, probe.access.Device, io.Discard); err == nil {
				changed = true
			}
		}
		if changed {
			return discoverProjects(dir, native, out, device, mode, false)
		}
	}
	rows := []projectAccess{}
	failures := map[string]int{}
	for _, probe := range probes {
		if probe.failure != "" {
			if probe.failure != "shadowed" {
				failures[probe.failure]++
			}
			continue
		}
		rows = append(rows, probe.access)
	}
	if mode == "--diagnostics" {
		state := "available"
		switch {
		case len(rows) > 0 && len(failures) > 0:
			state = "partial"
		case len(rows) == 0 && len(failures) == 0:
			state = "unconfigured"
		case len(rows) == 0:
			state = "unavailable"
		}
		return json.NewEncoder(out).Encode(map[string]any{"state": state, "verified": len(rows), "failures": failures})
	}
	if mode == "--access" {
		if device == uuid.Nil {
			rows = managedRoutes(rows)
		}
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

// Each worker owns a distinct result slot. Emit in discovery order.
func probeProjects(probes []projectProbe, native string, total, perProbe time.Duration) {
	deadline := time.Now().Add(total)
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range min(4, len(probes)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				probe := &probes[i]
				probe.failure = probe.check(native, deadline, perProbe)
			}
		}()
	}
	for i := range probes {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
}

func (probe *projectProbe) check(native string, deadline time.Time, limit time.Duration) string {
	if time.Until(deadline) <= 0 {
		return "timeout"
	}
	p, err := threadProfile(probe.path, native)
	if err != nil || p.Project == uuid.Nil || p.Token == "" || !validOrigin(p.Origin) || probe.expected != uuid.Nil && p.Project != probe.expected {
		return "invalid_profile"
	}
	if probe.expected == uuid.Nil {
		// A dedicated directory shadows the default even when it fails validation.
		if _, e := os.Stat(filepath.Join(probe.path, "Witchup", "projects", p.Project.String())); !os.IsNotExist(e) {
			return "shadowed"
		}
	}
	client, err := p.httpsClient()
	if err != nil {
		return "invalid_profile"
	}
	client.Timeout = min(limit, time.Until(deadline))
	if client.Timeout <= 0 {
		return "timeout"
	}
	start := time.Now()
	r, err := p.callWithClient(client, "status", remote.Request{})
	if err != nil {
		switch err {
		case coreHTTPError(401):
			return "revoked_or_invalid"
		case coreHTTPError(403), coreHTTPError(404):
			return "access_denied"
		}
		if time.Since(start) >= client.Timeout {
			return "timeout"
		}
		return "probe_failed"
	}
	var c struct {
		Pending   bool            `json:"access_pending"`
		Manager   uuid.UUID       `json:"managed_by"`
		Project   uuid.UUID       `json:"project_id"`
		Unified   bool            `json:"unified_device"`
		Workspace map[string]bool `json:"workspace_scopes"`
	}
	if len(r.Context) > 0 && (json.Unmarshal(r.Context, &c) != nil || c.Project != p.Project) {
		return "probe_failed"
	}
	if probe.device != uuid.Nil && (probe.device != r.Device || !c.Unified) {
		return "device_mismatch"
	}
	probe.pending = c.Pending && c.Unified && r.CodexDevice
	probe.access = projectAccess{c.Manager, p.Project, r.Device, p.Origin, probe.device != uuid.Nil, c.Unified, c.Workspace["project:create"]}
	return ""
}

// Prefer a verified primary route. Explicit --device selection always exposes
// the original identity for a running execution, even after consolidation.
func managedRoutes(rows []projectAccess) []projectAccess {
	type key struct {
		origin          string
		project, device uuid.UUID
	}
	primary := map[key]bool{}
	for _, r := range rows {
		if r.Manager == r.Device && r.Unified {
			primary[key{r.Origin, r.Project, r.Device}] = true
		}
	}
	result := []projectAccess{}
	for _, r := range rows {
		if r.Device != r.Manager && primary[key{r.Origin, r.Project, r.Manager}] {
			continue
		}
		result = append(result, r)
	}
	return result
}
