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
	dir := filepath.Join(home, ".agents", "skills", "witchup-remote")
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
