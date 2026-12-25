package board

import (
	"github.com/zxy920319/WuMode-Hub/internal/core/repository"
	"testing"
)

func TestRepositoryTarget(t *testing.T) {
	p, err := NewProject("project", "EX", "Example", Code)
	if err != nil {
		t.Fatal(err)
	}
	b := repository.Binding{ProjectID: "project", ID: "binding", Remote: repository.Remote{ID: 99, FullName: "owner/name"}, Branch: "main", Revision: 1, Method: "merge"}
	for _, x := range []struct{ id, parent, branch, want string }{
		{"root", "", "feature/root", "main"}, {"group", "root", "", "feature/root"}, {"parent", "group", "feature/parent", "feature/root"}, {"child", "parent", "feature/child", "feature/parent"},
	} {
		if _, err = p.AddTicket(Ticket{ID: x.id, ParentID: x.parent, Title: x.id, WorkBranch: x.branch}); err != nil {
			t.Fatal(err)
		}
		got, err := p.RepositoryTarget(x.id, b)
		if err != nil || got.BranchName != x.want {
			t.Fatal(x, got, err)
		}
	}
	b.ProjectID = "other"
	if _, err = p.RepositoryTarget("child", b); err != ErrInvalidScope {
		t.Fatal(err)
	}
}
