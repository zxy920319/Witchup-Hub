package main

import (
	"crypto/tls"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/zxy920319/witchup/internal/adapters/githubapp"
	"github.com/zxy920319/witchup/internal/core/knowledge"
)

func testMemoryAPI(t *testing.T, h *ownerServer, p, member uuid.UUID, token string) {
	t.Helper()
	ctx := t.Context()
	old := h.memorySource
	defer func() { h.memorySource = old }()
	h.memorySource = &githubapp.MemorySource{RepositoryID: 42, Branch: "main"}
	index := h.store.MemoryIndex(42, "main")
	_, err := h.store.Pool.Exec(ctx, "INSERT INTO memory_sources VALUES($1,$2,42,'main')", index.Workspace, index.Source)
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string, want int) memoryResult {
		t.Helper()
		req := httptest.NewRequest("GET", memoryPrefix+path, nil)
		req.Host = "core.test"
		req.TLS = &tls.ConnectionState{}
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		var out memoryResult
		if rec.Code != want || json.Unmarshal(rec.Body.Bytes(), &out) != nil {
			t.Fatalf("GET %s: %d want %d", path, rec.Code, want)
		}
		return out
	}
	post := func(route, body string, want int) memoryResult {
		t.Helper()
		req := httptest.NewRequest("POST", memoryPrefix+route, strings.NewReader(body))
		req.Host = "core.test"
		req.TLS = &tls.ConnectionState{}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Origin", h.origin)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		var result memoryResult
		if rec.Code != want || json.Unmarshal(rec.Body.Bytes(), &result) != nil {
			t.Fatalf("%s: %d want %d", route, rec.Code, want)
		}
		return result
	}
	search := "{\"project_id\":\"" + p.String() + "\",\"query\":\"Shared\""
	post("search", search+"}", 503)
	spaces := "projects/" + p.String() + "/spaces"
	get(spaces, 503)
	a := strings.Repeat("a", 40)
	project := knowledge.Project{ID: p.String(), Slug: "demo", Spaces: []string{"demo"}, Includes: []string{"spec:demo"}}
	doc := knowledge.Document{ID: "project:" + p.String(), Path: "data/projects/demo/project.md", Type: "project", Title: "Demo", Scope: "project", ProjectID: p.String(), Markdown: "# Demo", Body: "# Demo", BodyLine: 1}
	shared := knowledge.Document{ID: "spec:demo", Path: "data/spaces/demo/spec.md", Type: "spec", Title: "Shared", Scope: "space", SpaceID: "demo", Markdown: "# Shared", Body: "# Shared", BodyLine: 1}
	c := &knowledge.Corpus{Registry: &knowledge.Registry{Projects: map[string]knowledge.Project{project.ID: project}, Spaces: map[string]knowledge.Space{"demo": {ID: "demo", Name: "Demo"}}}, Commit: a, Documents: map[string]knowledge.Document{doc.ID: doc, shared.ID: shared}, Blobs: map[string]string{doc.Path: a, shared.Path: a}}
	c.Registry.Projects[member.String()] = knowledge.Project{ID: member.String(), Slug: "member", Spaces: []string{"other"}}
	c.Registry.Spaces["other"] = knowledge.Space{ID: "other", Name: "Other"}
	extra := doc
	extra.ProjectID = member.String()
	extra.ID = "project:" + member.String()
	extra.Path = "data/projects/member/project.md"
	c.Documents[extra.ID] = extra
	c.Blobs[extra.Path] = a
	for _, name := range []string{"only", "hidden"} {
		d := shared
		d.ID = "spec:" + name
		d.SpaceID = "other"
		d.Path = "data/spaces/other/" + name + ".md"
		c.Documents[d.ID] = d
		c.Blobs[d.Path] = a
	}
	project.Includes = []string{"spec:only"}
	c.Registry.Projects[p.String()] = project
	target, err := index.Target(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	id, err := index.Publish(ctx, target, c)
	if err != nil {
		t.Fatal(err)
	}
	result := get(spaces, 200)
	if len(result["spaces"].([]any)) != 1 || len(result["includes"].([]any)) != 1 {
		t.Fatal(result)
	}
	query := "?project_id=" + p.String() + "&snapshot="
	get("documents/spec:only"+query+id.String(), 200)
	get("documents/spec:hidden"+query+id.String(), 404)
	get("documents/spec:only"+query+id.String()+"&include_shared=false", 404)
	get("documents/"+extra.ID+query+id.String(), 404)
	path := "documents/spec:demo"
	get(path, 400)
	get(path+query+"old", 409)
	get(path+query+id.String()+"&include_shared=false", 404)
	get(path+query+id.String()+"&spaces=demo", 400)
	out := get(path+query+id.String(), 200)
	if out["markdown"] != shared.Markdown || out["commit"] != a || out["origin"].(map[string]any)["space_id"] != "demo" {
		t.Fatal(out)
	}
	for _, bad := range []string{`"limit":51`, `"limit":null`, `"types":[]`, `"types":["spec","spec"]`, `"spaces":[]`, `"query":"other"`} {
		post("search", search+","+bad+"}", 400)
	}
	for _, filter := range []string{`"types":["project"]`, `"include_shared":false`} {
		if len(post("search", search+","+filter+"}", 200)["hits"].([]any)) != 0 {
			t.Fatal(filter)
		}
	}
	res := post("search", search+`,"types":["spec"],"limit":1}`, 200)
	hits := res["hits"].([]any)
	if res["mode"] != "lexical" || res["snapshot"] != id.String() || len(hits) != 1 || hits[0].(map[string]any)["excerpt"] != shared.Body {
		t.Fatal(res)
	}
	chunk := "chunks/" + knowledge.SplitDocument(shared)[0].ID
	get(chunk+query+"old&include_shared=false", 404)
	hit := get(chunk+query+id.String(), 200)
	if hit["start_line"] != float64(1) || hit["text"] != shared.Body {
		t.Fatal(hit)
	}
}
