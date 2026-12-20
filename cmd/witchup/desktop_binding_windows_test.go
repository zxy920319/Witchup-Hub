package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
)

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
