package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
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

func TestOptionalSkills(t *testing.T) {
	home := t.TempDir()
	const name = "witchup-tasks"
	run := func(action, name string) error { return manageSelection(home, action, name, io.Discard) }
	if err := run("list", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(home, ".agents")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("inventory wrote files")
	}
	if err := run("sync", "../escape"); !errors.Is(err, invalid) {
		t.Fatal(err)
	}
	if err := run("install", name); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(home, ".agents", "skills")
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 1 || entries[0].Name() != name {
		t.Fatal("unexpected install", err)
	}
	if err := run("update", name); err != nil {
		t.Fatal(err)
	}
	guide := filepath.Join(root, name, "guide.md")
	if err := os.WriteFile(guide, []byte("local notes"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := run("sync", ""); !errors.Is(err, modified) {
		t.Fatal("overwrote edits", err)
	}
	if data, err := os.ReadFile(guide); err != nil || string(data) != "local notes" {
		t.Fatal("lost edits")
	}
	if status, err := skillStatus(home, name, "guide.md", "builtin"); err != nil || status != "protected" {
		t.Fatal(status, err)
	}
}

func TestSkillInventory(t *testing.T) {
	home := t.TempDir()
	if err := manageSkill(home, "sync", io.Discard); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	guide, err := os.ReadFile(filepath.Join(home, ".agents", "skills", "witchup-tasks", "guide.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, rule := range []string{
		"Goal is optional", "record the expected outcome", "specific contribution",
		"leave Goal empty", "never blocks work", "Definition of Done", "explicit human acceptance",
		"Example #138", "user-equivalent access", "HTTPS WebDAV", "goal.evidence",
	} {
		if !strings.Contains(string(guide), rule) {
			t.Errorf("synced task guide missing %q", rule)
		}
	}
	if err := manageSkill(home, "list", &out); err != nil {
		t.Fatal(err)
	}
	if strings.Count(out.String(), " current\n") != 11 {
		t.Fatal(out.String())
	}
	for _, name := range []string{"tasks", "ideas", "review", "desktop", "memory"} {
		if !strings.Contains(out.String(), "witchup-"+name+"/guide.md ") {
			t.Fatal(name)
		}
	}
}
