package githubapp

import (
	"context"
	"fmt"
	"strings"

	"github.com/zxy920319/WuMode-Hub/internal/core/evidence"
	"github.com/zxy920319/WuMode-Hub/internal/core/repository"
)

// Checks evaluates GitHub check runs and commit statuses. Each required
// name is paired with an App ID or status creator ID from the pinned policy.
type Checks struct {
	App            *App
	Target         repository.Target
	Head           string
	PolicyRevision uint64
	Runs, Statuses map[string]int64
}

type checkItem struct {
	ID                                       int64
	Name, Context, Status, Conclusion, State string
	Head                                     string `json:"head_sha"`
	App, Creator                             struct{ ID int64 }
}
type checkResponse struct {
	Total int         `json:"total_count"`
	Runs  []checkItem `json:"check_runs"`
}

func (c Checks) Verify(ctx context.Context, s evidence.Subject, d evidence.Dimension) (evidence.Verification, error) {
	if c.App == nil || d != evidence.Checks || c.PolicyRevision == 0 || len(c.Runs)+len(c.Statuses) == 0 || c.Head != s.Commit || !matches(c.Target, s) {
		return evidence.Verification{}, evidence.ErrInvalid
	}
	for _, rules := range []map[string]int64{c.Runs, c.Statuses} {
		for name, id := range rules {
			if strings.TrimSpace(name) == "" || id <= 0 {
				return evidence.Verification{}, evidence.ErrInvalid
			}
		}
	}
	detail := map[string]any{"runs": c.Runs, "statuses": c.Statuses, "revision": c.PolicyRevision, "head": c.Head}
	result := c.fetch(ctx, detail)
	id := fmt.Sprintf("%s/commit/%s/checks#policy-%d", strings.TrimSuffix(c.Target.Remote.URL(), ".git"), c.Head, c.PolicyRevision)
	v := c.App.observation(s, d, id, result, detail)
	v.Observation.PolicyRevision = c.PolicyRevision
	return v, nil
}

func (c Checks) fetch(ctx context.Context, detail map[string]any) evidence.Outcome {
	remote, err := c.App.Repository(ctx, c.Target.Remote.ID)
	if err != nil {
		return evidence.Unknown
	}
	if remote != c.Target.Remote {
		return evidence.Fail
	}
	result := evidence.Pass
	for _, group := range []struct {
		path  string
		rules map[string]int64
		run   bool
	}{
		{"check-runs?filter=latest&per_page=100", c.Runs, true}, {"statuses?per_page=100", c.Statuses, false},
	} {
		if len(group.rules) == 0 {
			continue
		}
		var data checkResponse
		path := "repos/" + remote.FullName + "/commits/" + c.Head + "/" + group.path
		var items []checkItem
		if group.run {
			if c.App.get(ctx, remote.ID, path, &data) != nil || data.Total != len(data.Runs) {
				return evidence.Unknown
			}
			items = data.Runs
		} else {
			// GitHub returns statuses newest first. A new status from a different
			// issuer also supersedes any older green result for the same context.
			var history []checkItem
			if c.App.get(ctx, remote.ID, path, &history) != nil {
				return evidence.Unknown
			}
			seen := map[string]bool{}
			for _, item := range history {
				if !seen[item.Context] {
					items = append(items, item)
					seen[item.Context] = true
				}
			}
		}
		// Never pass using a partial page or select one of several ambiguous
		// runs. The policy can be evaluated again after a workflow settles.

		detail[group.path] = items
		for name, issuer := range group.rules {
			count := 0
			outcome := evidence.Unknown
			for _, item := range items {
				if group.run {
					if item.Name != name || item.App.ID != issuer {
						continue
					}
					count++
					if item.Head != c.Head || item.ID <= 0 || item.Status != "completed" {
						continue
					}
					switch item.Conclusion {
					case "success":
						outcome = evidence.Pass
					case "failure", "timed_out", "cancelled", "action_required", "startup_failure":
						outcome = evidence.Fail
					}
				} else {
					if item.Context != name || item.Creator.ID != issuer {
						continue
					}
					count++
					if item.ID <= 0 {
						continue
					}
					switch item.State {
					case "success":
						outcome = evidence.Pass
					case "failure", "error":
						outcome = evidence.Fail
					}
				}
			}
			if count != 1 {
				outcome = evidence.Unknown
			}
			if outcome == evidence.Fail {
				return evidence.Fail
			}
			if outcome == evidence.Unknown {
				result = evidence.Unknown
			}
		}
	}
	return result
}
