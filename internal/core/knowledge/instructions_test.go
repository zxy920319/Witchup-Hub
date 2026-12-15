package knowledge

import "testing"

func TestPublishedScopes(t *testing.T) {
	r := Registry{Projects: map[string]Project{"p": {Spaces: []string{"z", "a"}, Includes: []string{"other"}}}}
	target := InstructionTarget{"p", "repo", "ui"}
	rules := []Instruction{
		{ID: "other", Scope: "space", SpaceID: "other"},
		{ID: "c", Scope: "component", ComponentID: "ui", ProjectID: "p"},
		{ID: "p", Scope: "project", ProjectID: "p"},
		{ID: "r", Scope: "repository", RepositoryID: "repo", ProjectID: "p"},
		{ID: "1", Scope: "space", SpaceID: "z"},
		{ID: "2", Scope: "space", SpaceID: "a"},
		{ID: "g", Scope: "global"},
	}
	for i := range rules {
		rules[i].Text = "published"
		rules[i].Version = "1"
	}
	for _, want := range []string{"g21prc", "g21p"} {
		got, err := r.ResolveInstructions(target, rules)
		if err != nil {
			t.Fatal(err)
		}
		var result string
		for _, in := range got {
			result += in.ID
		}
		if result != want {
			t.Fatal(result)
		}
		target = InstructionTarget{ProjectID: "p"}
	}
	rules[2].Rule = "visibility"
	rules[2].Value = "private"
	rules[6].Rule = "visibility"
	rules[6].Value = "public"
	if _, err := r.ResolveInstructions(target, rules); err != ErrInstructionConflict {
		t.Fatal(err)
	}
	rules[2].Version = ""
	if _, err := r.ResolveInstructions(target, rules); err != ErrInstructionsUnavailable {
		t.Fatal(err)
	}
	if _, err := r.ResolveInstructions(target, nil); err != ErrInstructionsUnavailable {
		t.Fatal(err)
	}
}
