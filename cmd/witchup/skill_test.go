package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestSkill(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, ".agents", "skills", "witchup")
	path := filepath.Join(dir, skillFile)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	run := func(action string) error { return manageSkill(home, action, io.Discard) }
	verify := func(file, want string) {
		t.Helper()
		data, err := os.ReadFile(file)
		must(err)
		if string(data) != want {
			t.Fatal("unexpected contents")
		}
	}
	must(run("install"))
	must(run("install"))
	must(run("update"))
	verify(path, skillCurrent)
	for _, data := range []string{"user content", skillV1 + "edit", skillCurrent + "edit", ""} {
		must(os.WriteFile(path, []byte(data), 0600))
		for _, action := range []string{"install", "update"} {
			if !errors.Is(run(action), modified) {
				t.Fatal("accepted modified skill")
			}
			verify(path, data)
		}
	}
	must(os.WriteFile(path, []byte(skillV1), 0600))
	must(run("update"))
	verify(path, skillCurrent)
	backups, err := filepath.Glob(filepath.Join(dir, "*.bak"))
	must(err)
	if len(backups) != 1 {
		t.Fatal("missing rollback copy")
	}
	verify(backups[0], skillV1)
	must(os.WriteFile(path, []byte(skillV2), 0600))
	must(run("update"))
	verify(path, skillCurrent)
}

func TestSkillRejectsLink(t *testing.T) {
	home := t.TempDir()
	target := t.TempDir()
	if err := os.Symlink(target, filepath.Join(home, ".agents")); err != nil {
		t.Skip("symlink unavailable")
	}
	if !errors.Is(manageSkill(home, "install", io.Discard), modified) {
		t.Fatal("followed directory link")
	}
	if entries, err := os.ReadDir(target); err != nil || len(entries) != 0 {
		t.Fatal("link target modified")
	}
}

func TestSyncSkill(t *testing.T) {
	home := t.TempDir()
	base := filepath.Join(home, ".agents", "skills")
	legacy := filepath.Join(base, "witchup-remote")
	if err := os.MkdirAll(legacy, 0700); err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(legacy, skillFile)
	for _, data := range []string{"edited", skillV3} {
		if err := os.WriteFile(old, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		err := manageSkill(home, "sync", io.Discard)
		if data == "edited" {
			b, _ := os.ReadFile(old)
			if !errors.Is(err, modified) || string(b) != data {
				t.Fatal("lost edits")
			}
		} else if err != nil {
			t.Fatal(err)
		}
	}
	if err := manageSkill(home, "sync", io.Discard); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(old); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("legacy active")
	}
	backups, _ := filepath.Glob(filepath.Join(legacy, "*.bak"))
	if len(backups) != 1 {
		t.Fatal("backup missing")
	}
	b, _ := os.ReadFile(backups[0])
	if string(b) != skillV3 {
		t.Fatal("backup changed")
	}
	b, _ = os.ReadFile(filepath.Join(base, "witchup", skillFile))
	if string(b) != skillCurrent {
		t.Fatal("missing unified skill")
	}
}
