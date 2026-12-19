package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	d "github.com/zxy920319/witchup/internal/desktop"
)

// The window runs its own pinned Client without an Agent identity. No desktop
// transport frame is proxied by the test. The Agent observes only Hub state.
func testWindow(t *testing.T, ctx context.Context, link, exe, origin, cert, mode, dir, native string, binding uuid.UUID, target d.Target, control io.Writer, server *bufio.Reader) {
	t.Helper()
	wants := map[string]string{"success": "exit_ok", "decline": "declined", "local": "stopped", "remote": "stopped", "offline": "stopped"}
	if wants[mode] == "" {
		t.Fatal("invalid window test")
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	frame := func(v any) []byte { b, e := json.Marshal(v); must(e); return b }
	digest := func(s string) (h d.Hash) { b, e := hex.DecodeString(s); must(e); copy(h[:], b); return }
	plan := d.Plan{Target: target, Capability: "dsh_proposal", Request: uuid.New(), Approval: uuid.New(), Worktree: sha256.Sum256(binding[:]), Baseline: digest("ee16916a5eec518989eb04df5bc9c19cd824bf15e58e13d4212d642b73860910"), Input: digest("0e52d8b7f7fa2fd62ed76a4d2347329131098a875808b93041d6d9b7b7289ff1")}
	if baseline := os.Getenv("WITCHUP_TEST_CODEX_BASELINE"); baseline != "" {
		input := os.Getenv("WITCHUP_TEST_CODEX_INPUT")
		if len(baseline) != 64 || len(input) != 64 {
			t.Fatal("invalid Codex commitments")
		}
		plan.Capability = "codex_filter_change"
		plan.Baseline = digest(baseline)
		plan.Input = digest(input)
		if mode == "success" {
			wants[mode] = "verified_change"
		}
	}
	root := t.TempDir()
	project := uuid.UUID(target.Project).String()
	slot := []string{"APPDATA=" + root, "CODEX_THREAD_ID=", "WEBVIEW2_USER_DATA_FOLDER=" + filepath.Join(root, "wv")}
	init := exec.CommandContext(ctx, exe, "desktop", "init", project, uuid.UUID(target.Execution).String(), origin, cert)
	init.Env = append(os.Environ(), slot...)
	verifier, e := init.Output()
	must(e)
	var fingerprint d.Hash
	must(d.Decode(bytes.TrimSpace(verifier), &fingerprint))
	owner := func(op string, v any) {
		_, err := fmt.Fprintf(control, "%s\n%s\n", op, frame(v))
		must(err)
		code, err := server.ReadString('\n')
		must(err)
		if strings.TrimSpace(code) != "200" {
			t.Fatal("owner", op, code)
		}
	}
	owner("pair", d.Pair{Plan: plan, Verifier: fingerprint})
	agent := func(op string, body any) d.Status {
		cmd := exec.CommandContext(ctx, exe, "--project", project, "desktop-"+op)
		cmd.Env = append(os.Environ(), "APPDATA="+dir, "CODEX_THREAD_ID="+native)
		cmd.Stdin = bytes.NewReader(frame(body))
		raw, e := cmd.Output()
		must(e)
		var s d.Status
		must(d.Decode(raw, &s))
		return s
	}
	windowCtx, cancel := context.WithTimeout(ctx, 80*time.Second)
	defer cancel()
	cmd := exec.CommandContext(windowCtx, link, "--desktop-proposal")
	cmd.Stdin = bytes.NewReader(frame(plan))
	cmd.Env = append(os.Environ(), slot...)
	must(cmd.Start())
	finished := make(chan error, 1)
	go func() { finished <- cmd.Wait() }()
	dispatched, cancelled := false, false
	last := ""
	for {
		select {
		case err := <-finished:
			state := agent("status", target)
			if mode == "offline" && state.Epoch != 2 {
				t.Fatal("missing recovery epoch", state.Epoch)
			}
			if err != nil || !dispatched || state.Available || state.Phase != wants[mode] || state.CancelRequested != (mode == "remote") || cancelled != state.CancelRequested {
				t.Fatalf("window %s: %v, phase=%s sequence=%d available=%v", mode, err, state.Phase, state.Sequence, state.Available)
			}
			owner("revoke", target)
			audit := mode
			if plan.Capability == "codex_filter_change" && mode == "success" {
				audit = "change"
			}
			_, e := fmt.Fprintln(control, "window-"+audit)
			must(e)
			t.Logf("window %s confirmed %s sequence=%d epoch=%d", mode, state.Phase, state.Sequence, state.Epoch)
			return
		case <-time.After(100 * time.Millisecond):
			s := agent("status", target)
			if last != s.Phase {
				last = s.Phase
				t.Log("Hub", last)
			}
			if s.Phase == "offered" && !dispatched {
				dispatched = agent("dispatch", plan).Phase == "dispatched"
			}
			if s.Phase == "launch" && mode == "remote" && !cancelled {
				c := agent("cancel", target)
				if c.Phase != "launch" || !c.CancelRequested {
					t.Fatal("stop acknowledged prematurely")
				}
				cancelled = true
			}
		}
	}
}
