package knowledge

import "testing"

func TestVisible(t *testing.T) {
	r := Registry{Projects: map[string]Project{
		"A":    {ID: "A", Spaces: []string{"one"}, Includes: []string{"explicit"}, Repositories: []Repository{{ID: "42"}}},
		"B":    {ID: "B", Spaces: []string{"one"}},
		"Home": {ID: "Home"},
	}, Spaces: map[string]Space{"one": {ID: "one"}, "two": {ID: "two"}}}
	allowed := true
	a := Access{ProjectID: "A", Shared: true, Permit: func(Document) bool { return allowed }}
	for _, d := range []Document{
		{Scope: "global", ID: "global"},
		{Scope: "space", SpaceID: "one", ID: "member"},
		{Scope: "space", SpaceID: "two", ID: "explicit"},
		{Scope: "project", ProjectID: "A", ID: "project"},
		{Scope: "repository", ProjectID: "A", RepositoryID: "42", ID: "repo"},
		{Scope: "component", ProjectID: "A", ComponentID: "ui", ID: "component"},
	} {
		if !r.Visible(a, d) {
			t.Fatal(d.ID)
		}
		a.Shared = false
		if r.Visible(a, d) != (d.ProjectID == "A") {
			t.Fatal("shared toggle", d.ID)
		}
		a.Shared = true
		allowed = false
		if r.Visible(a, d) {
			t.Fatal("stale authorization", d.ID)
		}
		allowed = true
	}
	for _, d := range []Document{
		{Scope: "space", SpaceID: "two", ID: "not-included"},
		{Scope: "project", ProjectID: "B", ID: "sibling"},
		{Scope: "repository", ProjectID: "A", RepositoryID: "99", ID: "unbound"},
		{Scope: "component", ProjectID: "A", ID: "unidentified"},
		{Scope: "mystery", ID: "unknown"},
	} {
		if r.Visible(a, d) {
			t.Fatal(d.ID)
		}
	}
	a.ProjectID = "Home"
	if r.Visible(a, Document{Scope: "space", SpaceID: "one", ID: "member"}) {
		t.Fatal("Home inherited space")
	}
}
