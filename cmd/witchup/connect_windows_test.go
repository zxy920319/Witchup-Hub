package main

import (
	"bytes"
	"github.com/google/uuid"
	"os"
	"path/filepath"
	"testing"
)

func TestBundleStorage(t *testing.T) {
	dir := t.TempDir()
	p, d := uuid.New(), uuid.New()
	b := bundle{Device: d, Hub: map[uuid.UUID]string{p: "hub-fixture"}, Memory: map[uuid.UUID]string{p: "mem-fixture"}, Vault: "vault-fixture"}
	if err := installBundle(dir, "https://hub.test", b); err != nil {
		t.Fatal(err)
	}
	slot := filepath.Join(dir, "Witchup", "projects", p.String())
	b.Hub[p] = "different"
	if installBundle(dir, "https://hub.test", b) == nil {
		t.Fatal("profile overwritten")
	}
	b.Device = uuid.New()
	if separate, e := installConnected(dir, "https://hub.test", b); !separate || e != nil {
		t.Fatal("device selection conflict")
	}
	alternate := filepath.Join(deviceDir(dir, b.Device), "Witchup", "projects", p.String())
	if pr, e := threadProfile(alternate, uuid.NewString()); e != nil || pr.Token != "different" {
		t.Fatal("device slot unavailable")
	}
	for range 2 {
		pr, err := threadProfile(slot, uuid.NewString())
		if err != nil || pr.Token != "hub-fixture" || pr.Project != p {
			t.Fatal("profile lost")
		}
	}
	for _, file := range []string{devicePath(slot), filepath.Join(dir, "Witchup", "products", "vault", d.String()+".dpapi"), filepath.Join(dir, "Witchup", "products", "memory", p.String()+".dpapi")} {
		raw, err := os.ReadFile(file)
		if err != nil || bytes.Contains(raw, []byte("-fixture")) {
			t.Fatal("unprotected or missing")
		}
	}
}
