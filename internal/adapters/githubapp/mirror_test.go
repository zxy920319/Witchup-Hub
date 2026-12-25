package githubapp

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zxy920319/WuMode-Hub/internal/core/repository"
)

func TestMirror(t *testing.T) {
	run := func(dir string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v %v %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	source, work, root := t.TempDir(), t.TempDir(), t.TempDir()
	run(source, "init", "--bare", "--initial-branch=main")
	run(work, "init", "--initial-branch=main")
	push := func() string {
		run(work, "-c", "user.name=fixture", "-c", "user.email=test@example.invalid", "commit", "--allow-empty", "-m", "external")
		run(work, "push", source, "main")
		return run(work, "rev-parse", "HEAD")
	}
	tip := push()
	m, err := new(App).NewMirror(root)
	if err != nil {
		t.Fatal(err)
	}
	b := repository.Binding{ID: "binding", ProjectID: "project", Revision: 1, Branch: "main", Method: "merge", Remote: repository.Remote{ID: 42, FullName: "team/renamed"}}
	target, err := b.Resolve()
	if err != nil {
		t.Fatal(err)
	}
	var busy atomic.Int32
	m.resolve = func(context.Context, repository.Target) (mirrorSource, error) {
		if busy.Add(1) != 1 {
			t.Error("concurrent repository sync")
		}
		defer busy.Add(-1)
		time.Sleep(time.Millisecond * 10)
		return mirrorSource{address: source, protocol: "file", tip: tip}, nil
	}
	if !m.Status(target, time.Hour).Stale {
		t.Fatal("empty mirror fresh")
	}
	first, err := m.Fetch(t.Context(), target)
	if err != nil || first.Stale || first.SHA != tip {
		t.Fatal(err, first)
	}
	dir := filepath.Join(root, "42.git")
	if run(dir, "remote") != "" || run(dir, "rev-parse", "--is-bare-repository") != "true" {
		t.Fatal("unexpected remote or worktree")
	}
	hooks := filepath.Join(dir, "hooks")
	if err = os.MkdirAll(hooks, 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(hooks, "reference-transaction"), []byte("#!/bin/sh\ntouch triggered\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	next := push()
	stale, err := m.Fetch(t.Context(), target)
	if err != ErrInvalid || !stale.Stale || stale.SHA != tip || run(dir, "rev-parse", "main") != tip {
		t.Fatal(stale, err)
	}
	tip = next
	results := make(chan error, 2)
	for range 2 {
		go func() { _, e := m.Fetch(t.Context(), target); results <- e }()
	}
	for range 2 {
		if e := <-results; e != nil {
			t.Fatal(e)
		}
	}
	if run(dir, "rev-parse", "main") != tip || m.Status(target, time.Hour).Stale {
		t.Fatal("not refreshed")
	}
	if _, err = os.Stat(filepath.Join(dir, "triggered")); !os.IsNotExist(err) {
		t.Fatal("hook executed")
	}
	source = filepath.Join(work, "missing")
	stale, err = m.Fetch(t.Context(), target)
	if err == nil || !stale.Stale || stale.Failure == "" || run(dir, "rev-parse", "main") != tip {
		t.Fatal(stale, err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	polls := 0
	m.Run(ctx, 10*time.Millisecond, func() []repository.Target {
		polls++
		if polls == 2 {
			cancel()
		}
		return []repository.Target{target}
	})
	if polls != 2 {
		t.Fatal(polls)
	}
}
