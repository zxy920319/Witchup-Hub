package main

import (
	"bytes"
	"encoding/json"
	"encoding/pem"
	"github.com/google/uuid"
	"github.com/zxy920319/witchup/internal/remote"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestIsolatedProjects(t *testing.T) {
	dir, native := t.TempDir(), uuid.NewString()
	device := uuid.New()
	a, b := uuid.New(), uuid.New()
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in remote.Request
		if json.NewDecoder(r.Body).Decode(&in) != nil || in.Native != native || r.Header.Get("Authorization") != "Bearer "+in.Project.String() {
			t.Error("wrong project credential")
		}
		w.Header().Set("Witchup-Version", remote.Version)
		c, _ := json.Marshal(map[string]any{"project_id": in.Project, "unified_device": true, "workspace_scopes": map[string]bool{"project:create": true}})
		json.NewEncoder(w).Encode(remote.Response{Session: in.Project, Device: device, Context: c})
	}))
	defer server.Close()
	for _, id := range []uuid.UUID{a, b} {
		root := dir
		if id == b {
			root = filepath.Join(dir, "Witchup", "projects", id.String())
		}
		if err := save(profilePath(root, native), profile{Origin: server.URL, Project: id, Native: native, Token: id.String(), Roots: pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})}); err != nil {
			t.Fatal(err)
		}
	}
	var buf bytes.Buffer
	if err := run([]string{"projects"}, dir, native, nil, &buf); err != nil {
		t.Fatal(err)
	}
	for _, id := range []uuid.UUID{a, b} {
		if !bytes.Contains(buf.Bytes(), []byte(id.String())) {
			t.Fatal("missing authorized project")
		}
		var out bytes.Buffer
		if err := run([]string{"--project", id.String(), "status"}, dir, native, nil, &out); err != nil || !bytes.Contains(out.Bytes(), []byte(id.String())) {
			t.Fatal("project switch failed", err)
		}
	}
	if run([]string{"--project", b.String(), "status"}, dir, uuid.NewString(), nil, &buf) == nil {
		t.Fatal("borrowed another session")
	}
	for _, id := range []uuid.UUID{device, uuid.New()} {
		root := filepath.Join(deviceDir(dir, id), "Witchup", "projects", b.String())
		if err := save(devicePath(root), profile{Origin: server.URL, Project: b, Token: b.String(), Roots: pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})}); err != nil {
			t.Fatal(err)
		}
	}
	buf.Reset()
	if err := run([]string{"projects", "--access"}, dir, native, nil, &buf); err != nil {
		t.Fatal(err)
	}
	var rows []projectAccess
	if json.Unmarshal(buf.Bytes(), &rows) != nil || len(rows) != 3 || rows[2] != (projectAccess{b, device, server.URL, true, true, true}) {
		t.Fatal("incorrect discovery")
	}
	buf.Reset()
	if err := run([]string{"projects"}, dir, native, nil, &buf); err != nil || bytes.Count(buf.Bytes(), []byte(b.String())) != 1 {
		t.Fatal("duplicate project")
	}
}
