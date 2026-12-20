package main

import (
	"bytes"
	"encoding/json"
	"encoding/pem"
	d "github.com/zxy920319/witchup/internal/desktop"
	"github.com/zxy920319/witchup/internal/remote"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
)

func TestDesktopDisconnectBoundEcho(t *testing.T) {
	for _, op := range []string{"disconnect", "probe"} {
		t.Run(op, func(t *testing.T) { checkBoundEcho(t, op) })
	}
}
func checkBoundEcho(t *testing.T, op string) {
	dir := t.TempDir()
	project, execution := uuid.New(), uuid.New()
	plan := d.Plan{Target: d.Target{Workspace: uuid.New(), Project: project, Device: uuid.New(), Operator: uuid.New(), Ticket: uuid.New(), Execution: execution, Snapshot: uuid.New(), Revision: 1}, Capability: "codex_text", Request: uuid.New(), Approval: uuid.New(), Worktree: d.Hash{1}, Baseline: d.Hash{2}, Input: d.Hash{3}}
	var calls atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(r.Body)
		if err != nil || !sameFrame(data, wireJSON(plan)) || r.URL.Path != d.Prefix+op || !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer wd1_") {
			t.Error("wrong disconnect request")
		}
		w.Header().Set("Witchup-Version", remote.Version)
		echo := plan
		switch calls.Add(1) {
		case 1:
			echo.Target.Snapshot = uuid.New()
		case 2:
			w.WriteHeader(403)
			return
		case 3:
			json.NewEncoder(w).Encode(true)
			return
		}
		key := "disconnected"
		if op == "probe" {
			key = "bound"
		}
		json.NewEncoder(w).Encode(map[string]any{key: echo})
	}))
	defer server.Close()
	roots := filepath.Join(dir, "fixture.pem")
	if err := os.WriteFile(roots, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}), 0600); err != nil {
		t.Fatal(err)
	}
	if err := desktopCommand([]string{"init", project.String(), execution.String(), server.URL, roots}, dir, bytes.NewReader(nil), io.Discard); err != nil {
		t.Fatal(err)
	}
	run := func(origin string, ok bool) {
		t.Helper()
		var out bytes.Buffer
		err := desktopCommand([]string{op, project.String(), execution.String(), origin}, dir, bytes.NewReader(wireJSON(plan)), &out)
		if (err == nil) != ok || ok && out.String() != "true\n" || !ok && out.Len() != 0 {
			t.Fatal("unexpected disconnect result", err)
		}
	}
	run("https://example.invalid", false)
	if calls.Load() != 0 {
		t.Fatal("wrong origin reached network")
	}
	for i := 0; i < 4; i++ {
		run(server.URL, i == 3)
	}
	if calls.Load() != 4 {
		t.Fatal("unexpected retry")
	}
}

func TestDesktopBindingLocalOnly(t *testing.T) {
	dir := t.TempDir()
	project, execution := uuid.NewString(), uuid.NewString()
	const origin = "https://example.invalid"
	var init bytes.Buffer
	if err := desktopCommand([]string{"init", project, execution, origin}, dir, bytes.NewReader(nil), &init); err != nil {
		t.Fatal(err)
	}
	slot := filepath.Join(dir, "Witchup", "desktop", project, execution+".dpapi")
	original, err := os.ReadFile(slot)
	if err != nil {
		t.Fatal(err)
	}
	check := func(p, e, o string, ok bool) {
		t.Helper()
		var output bytes.Buffer
		err := desktopCommand([]string{"check-binding", p, e, o}, dir, bytes.NewReader(nil), &output)
		if ok != (err == nil) || ok && !bytes.Equal(init.Bytes(), output.Bytes()) || !ok && output.Len() != 0 || bytes.Contains(output.Bytes(), []byte("wd1_")) {
			t.Fatal("unexpected local result")
		}
	}
	check(project, execution, origin, true)
	check(project, execution, "https://other.invalid", false)
	check(uuid.NewString(), execution, origin, false)
	check(project, uuid.NewString(), origin, false)
	unchanged, err := os.ReadFile(slot)
	if err != nil || !bytes.Equal(unchanged, original) {
		t.Fatal("profile changed")
	}
	if err := os.WriteFile(slot, []byte("damaged"), 0600); err != nil {
		t.Fatal(err)
	}
	check(project, execution, origin, false)
}
