package githubapp

import (
	"fmt"
	"github.com/zxy920319/WuMode-Hub/internal/core/evidence"
	"github.com/zxy920319/WuMode-Hub/internal/core/repository"
	"net/http"
	"strings"
	"testing"
)

func TestChecks(t *testing.T) {
	head := strings.Repeat("a", 40)
	scenario := ""
	a, _, _ := fake(t, func(r *http.Request) (*http.Response, error) {
		switch strings.TrimPrefix(r.URL.Path, "/repos/team/renamed/commits/"+head+"/") {
		case "/repositories/42":
			return reply(200, repoJSON), nil
		case "check-runs":
			if scenario == "offline" {
				return reply(503, "{}"), nil
			}
			sha, status, conclusion, issuer, total := head, "completed", "success", 9, 1
			switch scenario {
			case "old":
				sha = strings.Repeat("b", 40)
			case "pending":
				status = "queued"
			case "fail":
				conclusion = "failure"
			case "spoof":
				issuer = 3
			case "partial":
				total = 2
			case "skipped":
				conclusion = "skipped"
			}
			return reply(200, fmt.Sprintf(`{"total_count":%d,"check_runs":[{"name":"build","head_sha":"%s","app":{"id":%d},"id":4,"status":"%s","conclusion":"%s"}]}`, total, sha, issuer, status, conclusion)), nil
		case "statuses":
			state := "success"
			if scenario == "new failure" {
				state = "failure"
			}
			return reply(200, fmt.Sprintf(`[{"context":"test","creator":{"id":2},"id":8,"state":"%s"},{"context":"test","creator":{"id":2},"id":7,"state":"success"}]`, state)), nil
		}
		t.Fatal("wrong commit")
		return nil, nil
	})
	b := repository.Binding{ID: "binding", ProjectID: "project", Revision: 1, Branch: "main", Method: "merge", Remote: repository.Remote{ID: 42, FullName: "team/renamed"}}
	target, err := b.Resolve()
	if err != nil {
		t.Fatal(err)
	}
	c := Checks{a, target, head, 3, map[string]int64{"build": 9}, map[string]int64{"test": 2}}
	s := evidence.Subject{ProjectID: b.ProjectID, RepositoryID: b.ID, ConfigurationRevision: 1, Ref: target.Ref(), Commit: head}
	for name, want := range map[string]evidence.Outcome{"green": evidence.Pass, "fail": evidence.Fail, "new failure": evidence.Fail, "old": evidence.Unknown, "offline": evidence.Unknown, "spoof": evidence.Unknown, "partial": evidence.Unknown, "pending": evidence.Unknown, "skipped": evidence.Unknown} {
		scenario = name
		v, err := c.Verify(t.Context(), s, evidence.Checks)
		if err != nil || v.Observation.Outcome != want || v.Observation.PolicyRevision != 3 || v.Provider != "github" || v.Observation.Subject != s {
			t.Fatalf("%s %v %v", name, v, err)
		}
	}
	s.Commit = strings.Repeat("b", 40)
	if _, err := c.Verify(t.Context(), s, evidence.Checks); err != evidence.ErrInvalid {
		t.Fatal("different subject")
	}
}
