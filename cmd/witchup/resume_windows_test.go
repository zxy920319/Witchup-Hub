package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/zxy920319/witchup/internal/remote"
)

func TestResume(t *testing.T) {
	home := t.TempDir()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	// Windows CI can expose TEMP through a short name or junction.
	// Bind the fixture to the same canonical checkout expected in production.
	home, err := filepath.EvalSymlinks(home)
	must(err)
	dir := filepath.Join(home, "Work & Test")
	must(os.Mkdir(dir, 0700))
	a := action{Device: uuid.New(), Session: uuid.New(), Native: uuid.NewString(), Directory: dir, Binary: filepath.Join(home, "codex.exe")}
	current := remote.Response{Device: a.Device, Session: a.Session, Provider: "codex", LocalPath: dir}
	must(a.verify(current))
	for _, change := range []func(*remote.Response){
		func(c *remote.Response) { c.Busy = true },
		func(c *remote.Response) { c.Device = uuid.New() },
		func(c *remote.Response) { c.Session = uuid.New() },
		func(c *remote.Response) { c.Provider = "other" },
		func(c *remote.Response) { c.LocalPath = home },
	} {
		c := current
		change(&c)
		if a.verify(c) == nil {
			t.Fatal("unsafe resume")
		}
	}
	sessions := filepath.Join(home, "sessions")
	must(os.Mkdir(sessions, 0700))
	if a.localSession(home) == nil {
		t.Fatal("missing local session")
	}
	path := filepath.Join(sessions, "rollout-test-"+a.Native+".jsonl")
	meta := func(id, cwd string) {
		b, err := json.Marshal(map[string]any{"type": "session_meta", "payload": map[string]string{"id": id, "cwd": cwd}})
		must(err)
		must(os.WriteFile(path, b, 0600))
	}
	meta(uuid.NewString(), dir)
	if a.localSession(home) == nil {
		t.Fatal("wrong native ID")
	}
	meta(a.Native, home)
	if a.localSession(home) == nil {
		t.Fatal("wrong local checkout")
	}
	meta(a.Native, dir)
	must(a.localSession(home))
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	must(err)
	if !errors.Is(a.localSession(home), busy) {
		t.Fatal("open writer")
	}
	must(f.Close())
	uri, err := issueAction(home, a)
	must(err)
	for _, link := range []string{uri + "?cmd=test", uri + "/other", uri + "#x", uriPrefix + "..", uri + "%20"} {
		if _, err = takeAction(home, link, time.Now()); err == nil {
			t.Fatal("accepted altered URI")
		}
	}
	if _, err = takeAction(t.TempDir(), uri, time.Now()); err == nil {
		t.Fatal("foreign device")
	}
	results := make(chan error, 2)
	for range 2 {
		go func() {
			item, err := takeAction(home, uri, time.Now())
			if err == nil {
				cmd := item.command()
				if cmd.Dir != dir || !slices.Equal(cmd.Args, []string{a.Binary, "--no-daemon", "resume", "--cd", dir, a.Native}) {
					err = invalid
				}
			}
			results <- err
		}()
	}
	first, second := <-results, <-results
	if (first == nil) == (second == nil) {
		t.Fatalf("expected one successful consumer, got %v and %v", first, second)
	}
	uri, err = issueAction(home, a)
	must(err)
	if _, err = takeAction(home, uri, time.Now().Add(time.Minute)); err == nil {
		t.Fatal("expired action")
	}
	unlock, err := writerLock(home, a.Native)
	must(err)
	if _, err = writerLock(home, a.Native); !errors.Is(err, busy) {
		t.Fatal("second writer")
	}
	unlock()
	unlock, err = writerLock(home, a.Native)
	must(err)
	unlock()
}
