package main

import (
	"errors"
	"fmt"
	"github.com/google/uuid"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetupPreservesFiles(t *testing.T) {
	root := t.TempDir()
	dir := t.TempDir()
	p := projectSetup{ID: uuid.New(), Name: "Photos", Goal: "Organize photos"}
	path := filepath.Join(root, "PROJECT.md")
	if err := os.WriteFile(path, []byte("Human text"), 0600); err != nil {
		t.Fatal(err)
	}
	a, e := initialize(dir, root, "", false, p)
	if e != nil || a.Files["PROJECT.md"] != "preserved" || a.Files["CHARTER.md"] != "missing" {
		t.Fatal(a, e)
	}
	b, e := initialize(dir, root, "", true, p)
	if e != nil || b.Git != "initialized" || b.Files["CHARTER.md"] != "created" {
		t.Fatal(b, e)
	}
	c, e := initialize(dir, root, "", true, p)
	if e != nil || c.Files["docs/CHANGELOG.md"] != "preserved" {
		t.Fatal(c, e)
	}
	raw, _ := os.ReadFile(path)
	if string(raw) != "Human text" {
		t.Fatal("overwritten")
	}
}
func TestPrivateCreationLostResponse(t *testing.T) {
	state := t.TempDir()
	p := projectSetup{ID: uuid.New()}
	calls := 0
	visible := false
	fake := func(dir, exe string, args ...string) (string, error) {
		path := strings.Join(args, " ")
		if strings.Contains(path, "--method POST") {
			calls++
			return "", errors.New("timeout")
		}
		if strings.Contains(path, "orgs/") {
			return "{}", nil
		}
		if visible {
			return fmt.Sprintf(`{"full_name":"a/b","id":9,"private":true,"description":"Witchup project %s"}`, p.ID), nil
		}
		return "", errors.New("unavailable")
	}
	for i := 0; i < 2; i++ {
		if status, _ := ensureRemote(".", state, "a/b", p, fake); status != "pending-verification" {
			t.Fatal(status)
		}
	}
	visible = true
	status, id := ensureRemote(".", state, "a/b", p, fake)
	if calls != 1 || status != "verified" || id != 9 {
		t.Fatal(calls, status, id)
	}
	if status, _ := ensureRemote(".", state, "a/c", p, fake); status != "conflict" {
		t.Fatal(status)
	}
}
