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
	"sync/atomic"
	"testing"
	"time"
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
	if json.Unmarshal(buf.Bytes(), &rows) != nil || len(rows) != 3 || rows[2] != (projectAccess{uuid.Nil, b, device, server.URL, true, true, true}) {
		t.Fatal("incorrect discovery")
	}
	buf.Reset()
	if err := run([]string{"projects"}, dir, native, nil, &buf); err != nil || bytes.Count(buf.Bytes(), []byte(b.String())) != 1 {
		t.Fatal("duplicate project")
	}
}

func TestProjectDiagnostics(t *testing.T) {
	dir, native := t.TempDir(), uuid.NewString()
	diagnose := func() string {
		var buf bytes.Buffer
		if err := run([]string{"projects", "--diagnostics"}, dir, native, nil, &buf); err != nil {
			t.Fatal(err)
		}
		return buf.String()
	}
	if !bytes.Contains([]byte(diagnose()), []byte("unconfigured")) {
		t.Fatal("empty config")
	}
	good, revoked, device := uuid.New(), uuid.New(), uuid.New()
	var live, peak atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Witchup-Version", remote.Version)
		var in remote.Request
		if json.NewDecoder(r.Body).Decode(&in) != nil {
			t.Error("decode")
			return
		}
		switch in.Project {
		case revoked:
			w.WriteHeader(401)
		case good:
			json.NewEncoder(w).Encode(remote.Response{Session: in.Project, Device: device})
		default:
			n := live.Add(1)
			defer live.Add(-1)
			for prev := peak.Load(); n > prev && !peak.CompareAndSwap(prev, n); prev = peak.Load() {
			}
			<-r.Context().Done()
		}
	}))
	defer server.Close()
	makeProbe := func(id uuid.UUID) projectProbe {
		root := filepath.Join(dir, "Witchup", "projects", id.String())
		if err := save(profilePath(root, native), profile{Origin: server.URL, Project: id, Native: native, Token: "private-token", Roots: pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})}); err != nil {
			t.Fatal(err)
		}
		return projectProbe{path: root, expected: id}
	}
	makeProbe(good)
	makeProbe(revoked)
	got := diagnose()
	for _, secret := range []string{"private-token", server.URL, revoked.String(), good.String(), device.String()} {
		if bytes.Contains([]byte(got), []byte(secret)) {
			t.Fatal("diagnostic disclosure")
		}
	}
	if !bytes.Contains([]byte(got), []byte("partial")) || !bytes.Contains([]byte(got), []byte("revoked_or_invalid")) {
		t.Fatal(got)
	}
	probes := []projectProbe{makeProbe(uuid.New()), makeProbe(good), makeProbe(revoked)}
	for range 10 {
		probes = append(probes, makeProbe(uuid.New()))
	}
	start := time.Now()
	probeProjects(probes, native, time.Second, 750*time.Millisecond)
	if time.Since(start) > 2*time.Second || peak.Load() < 2 || peak.Load() > 4 || probes[0].failure != "timeout" || probes[1].access.Project != good || probes[2].failure != "revoked_or_invalid" || probes[len(probes)-1].failure != "timeout" {
		t.Fatal("probe budget or classification", peak.Load(), probes[0].failure, probes[2].failure)
	}
}

func TestApprovedAccessPickup(t *testing.T) {
	dir, native := t.TempDir(), uuid.NewString()
	d, a, b := uuid.New(), uuid.New(), uuid.New()
	var picked atomic.Bool
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Witchup-Version", remote.Version)
		if r.URL.Path == remote.Prefix+"sync-access" {
			if r.Header.Get("Authorization") != "Bearer fixture-primary" || picked.Swap(true) {
				t.Error("wrong pickup")
			}
			json.NewEncoder(w).Encode(bundle{Device: d, Hub: map[uuid.UUID]string{b: "fixture-new"}, Memory: map[uuid.UUID]string{b: "fixture-memory"}})
			return
		}
		var in remote.Request
		if json.NewDecoder(r.Body).Decode(&in) != nil || in.Native != native || r.Header.Get("Authorization") != "Bearer "+map[uuid.UUID]string{a: "fixture-primary", b: "fixture-new"}[in.Project] {
			t.Error("route mismatch")
		}
		c, _ := json.Marshal(map[string]any{"project_id": in.Project, "managed_by": d, "unified_device": true, "access_pending": in.Project == a && !picked.Load()})
		json.NewEncoder(w).Encode(remote.Response{Session: in.Project, Device: d, CodexDevice: true, Context: c})
	}))
	defer server.Close()
	root := deviceDir(dir, d)
	slot := filepath.Join(root, "Witchup", "projects", a.String())
	if err := save(devicePath(slot), profile{Origin: server.URL, Project: a, Token: "fixture-primary", Roots: pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})}); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run([]string{"projects", "--access"}, dir, native, nil, &out); err != nil {
		t.Fatal(err)
	}
	var routes []projectAccess
	if json.Unmarshal(out.Bytes(), &routes) != nil || !picked.Load() || len(routes) != 2 || bytes.Contains(out.Bytes(), []byte("fixture-")) {
		t.Fatal("missing or unsafe pickup")
	}
	if m, e := load(filepath.Join(root, "Witchup", "products", "memory", b.String()+".dpapi")); e != nil || m.Native != d.String() || m.Token != "fixture-memory" {
		t.Fatal("product slot")
	}
	alias := routes[0]
	alias.Device = uuid.New()
	if len(managedRoutes(append(routes, alias))) != 2 || len(managedRoutes([]projectAccess{alias})) != 1 {
		t.Fatal("alias routing")
	}
}
