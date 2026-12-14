package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"

	"github.com/google/uuid"
	"github.com/zxy920319/witchup/internal/remote"
)

// Only inspect the current native thread and device profiles. The server
// must revalidate every grant before the corresponding ID is returned.
func projects(dir, native string, out io.Writer) error {
	if dir == "" || native == "" {
		return invalid
	}
	base := filepath.Join(dir, "Witchup", "projects")
	entries, err := os.ReadDir(base)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	ids := []uuid.UUID{}
	seen := map[uuid.UUID]bool{}
	probe := func(path string, expected uuid.UUID) {
		p, err := threadProfile(path, native)
		if err != nil || p.Project == uuid.Nil || expected != uuid.Nil && p.Project != expected || seen[p.Project] {
			return
		}
		if _, err = p.call("status", remote.Request{}); err == nil {
			ids = append(ids, p.Project)
			seen[p.Project] = true
		}
	}
	for _, entry := range entries {
		id, e := uuid.Parse(entry.Name())
		if e == nil && id != uuid.Nil && entry.IsDir() && id.String() == entry.Name() {
			probe(filepath.Join(base, entry.Name()), id)
		}
	}
	probe(dir, uuid.Nil)
	return json.NewEncoder(out).Encode(ids)
}
