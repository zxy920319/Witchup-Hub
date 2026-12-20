package main

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/zxy920319/witchup/internal/remote"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Test the actual CLI entry in a dedicated subprocess. The process-local
// HKCU mapping is installed before invoking the command. No URL is opened.
func TestURIRegistrationIsolated(t *testing.T) {
	const marker = "WITCHUP_TEST_URI_CHILD"
	if os.Getenv(marker) != "isolated" {
		exe, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(exe, "-test.run=^TestURIRegistrationIsolated$")
		cmd.Env = []string{"SystemRoot=" + os.Getenv("SystemRoot"), "TEMP=" + t.TempDir(), "TMP=" + t.TempDir(), marker + "=isolated"}
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated URI check: %v %s", err, output)
		}
		return
	}
	const handler = "Software\\Classes\\witchup-core"
	base := "Software\\Witchup-URITest-" + uuid.NewString()
	key, exists, err := registry.CreateKey(registry.CURRENT_USER, base, registry.ALL_ACCESS)
	if err != nil || exists {
		t.Fatal("temporary registry key unavailable")
	}
	defer func() {
		for _, path := range []string{handler + "\\shell\\open\\command", handler + "\\shell\\open", handler + "\\shell", handler, "Software\\Classes", "Software"} {
			if err := registry.DeleteKey(key, path); err != nil && !errors.Is(err, registry.ErrNotExist) {
				t.Error(err)
			}
		}
		key.Close()
		if err := registry.DeleteKey(registry.CURRENT_USER, base); err != nil {
			t.Error(err)
		}
	}()
	hook := windows.NewLazySystemDLL("advapi32.dll").NewProc("RegOverridePredefKey")
	// The native predefined handle is a signed LONG widened to pointer size.
	predefined := registry.CURRENT_USER
	current := uintptr(int32(predefined))
	if result, _, _ := hook.Call(current, uintptr(key)); result != 0 {
		t.Fatalf("registry isolation unavailable: %d", result)
	}
	defer func() {
		if result, _, _ := hook.Call(current, 0); result != 0 {
			t.Error("could not restore process key")
		}
	}()
	// Verify that the predefined handle sees the unique sentinel before writing.
	sentinel := uuid.NewString()
	probe, _, err := registry.CreateKey(key, "Software", registry.ALL_ACCESS)
	if err != nil {
		t.Fatal(err)
	}
	defer probe.Close()
	if err = probe.SetStringValue("fixture", sentinel); err != nil {
		t.Fatal(err)
	}
	mapped, err := registry.OpenKey(registry.CURRENT_USER, "Software", registry.READ)
	if err != nil {
		t.Fatal(err)
	}
	markerValue, _, err := mapped.GetStringValue("fixture")
	mapped.Close()
	if err != nil || markerValue != sentinel {
		t.Fatal("incorrect mapping")
	}
	run := func() error { return resumeCommand([]string{"register-uri"}, "", "", io.Discard) }
	if err = run(); err != nil {
		t.Fatal(err)
	}
	entry, err := registry.OpenKey(key, handler, registry.READ)
	if err != nil {
		t.Fatal(err)
	}
	defer entry.Close()
	if protocol, _, err := entry.GetStringValue("URL Protocol"); err != nil || protocol != "" {
		t.Fatal("protocol not registered")
	}
	command, err := registry.OpenKey(entry, "shell\\open\\command", registry.READ|registry.WRITE)
	if err != nil {
		t.Fatal(err)
	}
	defer command.Close()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	want := "\"" + exe + "\" open-uri \"%1\""
	if value, _, err := command.GetStringValue(""); err != nil || value != want {
		t.Fatal("wrong launch target")
	}
	if err = command.SetStringValue("", "stale fixture"); err != nil {
		t.Fatal(err)
	}
	if run() == nil {
		t.Fatal("existing command replaced")
	}
	if value, _, err := command.GetStringValue(""); err != nil || value != "stale fixture" {
		t.Fatal("conflict not preserved")
	}
}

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
