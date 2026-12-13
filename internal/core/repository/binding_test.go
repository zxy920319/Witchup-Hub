package repository

import (
	"errors"
	"testing"
)

func TestBinding(t *testing.T) {
	r := Remote{123, "Example/Repo"}
	for _, url := range []string{"https://github.com/example/repo", "https://github.com/Example/Repo.git"} {
		if r.CheckURL(url) != nil {
			t.Fatal(url)
		}
	}
	for _, url := range []string{"https://github.com/example/different", "https://example.test/Example/Repo", "file:///tmp/Repo", "https://github.com/Example/Repo?token=bad", "https://user@github.com/Example/Repo", "https://github.com/Example/%52epo", "https://github.com/Example/Repo/../Repo"} {
		if r.CheckURL(url) == nil {
			t.Fatal(url)
		}
	}
	for _, branch := range []string{"HEAD", "@", "--foo", "refs/heads/main", ".git/config", "feature//one", "a/b.lock", "a:b", "a@{1}", "..", "main\n", "trailing.", "fake\\path"} {
		if ValidBranch(branch) {
			t.Fatal(branch)
		}
	}
	if _, err := (Binding{}).Resolve(); !errors.Is(err, ErrUnbound) {
		t.Fatal(err)
	}
	b := Binding{"project", "id", r, "main", "merge", 1}
	pinned, err := b.Resolve("", "feature/我的分支", "higher")
	if err != nil || pinned.Ref() != "refs/heads/feature/我的分支" {
		t.Fatal(pinned, err)
	}
	snap, err := pinned.Snapshot()
	if err != nil || snap.GitHubID != "123" || snap.ConfigurationRevision != 1 || snap.IntegrationBranch != pinned.BranchName {
		t.Fatal(snap, err)
	}
	for _, change := range []func(*Target){
		func(v *Target) { v.Revision++ }, func(v *Target) { v.BranchName = "main" }, func(v *Target) { v.Remote.ID++ }, func(v *Target) { v.Method = "rebase" }, func(v *Target) { v.ProjectID = "different" },
	} {
		v := pinned
		change(&v)
		if !errors.Is(pinned.Check(v), ErrChanged) {
			t.Fatal(v)
		}
	}
}
