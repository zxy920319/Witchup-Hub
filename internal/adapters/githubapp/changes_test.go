package githubapp

import (
	"fmt"
	"github.com/zxy920319/WuMode-Hub/internal/core/repository"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestExternal(t *testing.T) {
	base, tip := strings.Repeat("a", 40), strings.Repeat("b", 40)
	a, _, _ := fake(t, func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/repositories/42":
			return reply(200, repoJSON), nil
		case "/repos/team/renamed/compare/" + base + "..." + tip:
			return reply(200, fmt.Sprintf(`{"base_commit":{"sha":"%s"},"status":"ahead","ahead_by":1,"commits":[{"sha":"%s","parents":[{"sha":"%s"}]}]}`, base, tip, base)), nil
		case "/repos/team/renamed/commits/" + tip + "/pulls":
			return reply(200, fmt.Sprintf(`[{"number":7,"merged_at":"2026-01-01T10:00:00Z","base":{"ref":"main","repo":{"id":42}},"merge_commit_sha":"%s"}]`, tip)), nil
		}
		t.Fatal("unexpected read")
		return nil, nil
	})
	b := repository.Binding{ID: "binding", ProjectID: "project", Revision: 1, Branch: "main", Method: "merge", Remote: repository.Remote{ID: 42, FullName: "team/renamed"}}
	f := Freshness{Success: time.Now(), SHA: tip}
	changes, err := a.Changes(t.Context(), b, base, f)
	if err != nil || len(changes) != 1 || changes[0].PR != 7 || changes[0].SHA != tip {
		t.Fatal(err, changes)
	}
	f.Stale = true
	if _, err = a.Changes(t.Context(), b, base, f); err == nil {
		t.Fatal("stale")
	}
}
