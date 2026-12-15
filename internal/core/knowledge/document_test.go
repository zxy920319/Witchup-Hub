package knowledge

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const demoDoc = `---
schema_version: '1.0'
id: project:af201163-b825-4eb6-995d-6549da040118
type: project
project_id: af201163-b825-4eb6-995d-6549da040118
title: Demo
scope: project
revision: 1
updated_at: '2026-01-02T00:00:00Z'
source: {system: git, ref: demo}
---
# Demo
`

func TestDocument(t *testing.T) {
	r, err := ReadRegistry([]byte(projectList), []byte(spaceList), known)
	if err != nil {
		t.Fatal(err)
	}
	const root = "data/projects/demo/"
	d, err := r.ParseDocument(root+"project.md", demoDoc)
	if err != nil || d.BodyLine != 12 || d.Free || d.Body != "# Demo\n" {
		t.Fatal(d, err)
	}
	plain := strings.ReplaceAll(demoDoc, "'2026-01-02T00:00:00Z'", "2026-01-02T00:00:00+00:00")
	if p, err := r.ParseDocument(root+"project.md", plain); err != nil || p.Metadata["updated_at"] != "2026-01-02T00:00:00+00:00" {
		t.Fatal("lost plain timestamp")
	}
	for _, bad := range []string{"# Demo", strings.Replace(demoDoc, "revision: 1", "revision: 1\nrevision: 2", 1), strings.Replace(demoDoc, "Demo", "!invalid Demo", 1), strings.Replace(demoDoc, "ref: demo", "ref: !tag demo", 1), strings.Replace(demoDoc, "revision: 1", "revision: .nan", 1), strings.TrimSuffix(demoDoc, "# Demo\n"), strings.Replace(demoDoc, "scope: project", "scope: global", 1)} {
		if _, err := r.ParseDocument(root+"project.md", bad); !errors.Is(err, ErrDocument) {
			t.Fatal(bad)
		}
	}
	note := "---\ntype: instruction\nvisibility: public\n---\n~~~\n# Fake\n~~~\n# Real\n"
	d, err = r.ParseDocument(root+"中&文.md", note)
	if err != nil || !d.Free || d.Metadata != nil || d.Title != "Real" || d.Type != "note" || d.Markdown != note || d.ID != "note:free-9fe79e27bfa6fdd0736b701446ef65e3f04c0fa3d13eb0e9ed762671bbd36b81" {
		t.Fatal(d, err)
	}
	moved, err := r.ParseDocument(root+"moved.md", note)
	if err != nil || moved.ID == d.ID {
		t.Fatal(moved, err)
	}
	for _, bad := range []string{"---\nschema_version: '1.0'\nid: note:bad\n---\n# Demo", "---\nschema_version: '1.0'\nid: note:bad\n# Demo", "---\na: &x test\nb: *x\n---\n# Demo"} {
		if _, err := r.ParseDocument(root+"bad.md", bad); err != ErrDocument {
			t.Fatal("downgraded invalid record")
		}
	}
}
func TestDocumentCorpus(t *testing.T) {
	dir := os.Getenv("MI_CORPUS")
	if dir == "" {
		t.Skip("optional Git archive")
	}
	read := func(name string) []byte {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	r, err := ReadRegistry(read("registry/projects.yaml"), read("registry/spaces.yaml"), func(string) bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	err = fs.WalkDir(os.DirFS(dir), "data", func(name string, item fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if item.IsDir() || !strings.HasSuffix(name, ".md") {
			return nil
		}
		d, err := r.ParseDocument(name, string(read(name)))
		if err == ErrSkip {
			return nil
		}
		if err != nil || d.Free || d.ID == "" {
			t.Errorf("%s: %v", name, err)
		}
		count++
		return nil
	})
	if err != nil || count != 27 {
		t.Fatal(count, err)
	}
}

func TestScopedDocuments(t *testing.T) {
	r, err := ReadRegistry([]byte(projectList), []byte(spaceList), known)
	if err != nil {
		t.Fatal(err)
	}
	base := strings.NewReplacer("id: project:"+demoID, "id: knowledge:demo", "type: project", "type: knowledge").Replace(demoDoc)
	for scope, extra := range map[string]string{"component": "component_id: ui", "repository": "repository_id: '42'"} {
		raw := strings.Replace(base, "scope: project", "scope: "+scope+"\n"+extra, 1)
		d, err := r.ParseDocument("data/projects/demo/one.md", raw)
		moved, err2 := r.ParseDocument("data/projects/demo/sub/two.md", raw)
		if err != nil || err2 != nil || d.Scope != scope || d.ID != moved.ID {
			t.Fatal(d, err, err2)
		}
		if _, err := r.ParseDocument("data/projects/demo/bad.md", strings.Replace(raw, extra, "", 1)); err != ErrDocument {
			t.Fatal("missing ownership")
		}
	}
}
