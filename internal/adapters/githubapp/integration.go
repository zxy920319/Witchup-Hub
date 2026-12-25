package githubapp

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/google/go-github/v93/github"
	"github.com/zxy920319/WuMode-Hub/internal/core/evidence"
	"github.com/zxy920319/WuMode-Hub/internal/core/repository"
)

var sha = regexp.MustCompile("^[0-9a-f]{40}$")

func validSHA(s string) bool { return sha.MatchString(s) && strings.Trim(s, "0") != "" }

// Integration is bound by the server to the recorded PR, reviewed head
// and target tip immediately before merge. Reconcile a moved base first.
type Integration struct {
	App        *App
	Target     repository.Target
	Number     int
	Head, Base string
}

func matches(t repository.Target, s evidence.Subject) bool {
	return t.Check(t) == nil && s.RepositoryID == t.ID && s.ProjectID == t.ProjectID && s.ConfigurationRevision == t.Revision && s.Ref == t.Ref() && validSHA(s.Commit)
}

func (a *App) observation(s evidence.Subject, d evidence.Dimension, id string, result evidence.Outcome, detail any) evidence.Verification {
	raw, _ := json.Marshal(detail)
	return evidence.Verification{Provider: "github", ExternalID: id, Observation: evidence.Observation{Subject: s, Dimension: d, ObservedAt: a.now().UTC(), Digest: fmt.Sprintf("%x", sha256.Sum256(raw)), Outcome: result, ArtifactRef: id}}
}

func (i Integration) Verify(ctx context.Context, s evidence.Subject, d evidence.Dimension) (evidence.Verification, error) {
	t := i.Target
	if i.App == nil || d != evidence.Integration || i.Number <= 0 || !validSHA(i.Base) || i.Head != s.Commit || !matches(t, s) {
		return evidence.Verification{}, evidence.ErrInvalid
	}
	id := fmt.Sprintf("%s/pull/%d", strings.TrimSuffix(t.Remote.URL(), ".git"), i.Number)
	result, merge, tip := i.check(ctx)
	detail := []string{t.Method, i.Base, i.Head, merge, tip, t.Ref(), string(result)}
	if validSHA(merge) && validSHA(tip) {
		id += fmt.Sprintf("#%s/%s/%s", t.Method, merge, tip)
	}
	v := i.App.observation(s, d, id, result, detail)
	if result == evidence.Pass {
		v.Observation.IntegratedSHA = merge
	}
	return v, nil
}

func (i Integration) check(ctx context.Context) (evidence.Outcome, string, string) {
	t := i.Target
	remote, err := i.App.Repository(ctx, t.Remote.ID)
	if err != nil {
		return evidence.Unknown, "", ""
	}
	if remote != t.Remote {
		return evidence.Fail, "", ""
	}
	get := func(path string, out any) error {
		return i.App.get(ctx, remote.ID, "repos/"+remote.FullName+"/"+path, out)
	}
	var pr github.PullRequest
	if err = get(fmt.Sprintf("pulls/%d", i.Number), &pr); err != nil {
		return evidence.Unknown, "", ""
	}
	merge := pr.GetMergeCommitSHA()
	if pr.GetNumber() != i.Number || !pr.GetMerged() || pr.GetState() != "closed" || pr.GetHead().GetSHA() != i.Head || pr.GetBase().GetRef() != t.BranchName || pr.GetBase().GetRepo().GetID() != remote.ID || pr.GetHead().GetRepo().GetID() != remote.ID || !validSHA(merge) || pr.GetCommits() < 1 {
		return evidence.Fail, "", ""
	}
	var result github.RepositoryCommit
	if get("commits/"+merge, &result) != nil {
		return evidence.Unknown, merge, ""
	}
	if result.GetSHA() != merge || len(result.Parents) == 0 {
		return evidence.Fail, merge, ""
	}
	first := result.Parents[0].GetSHA()
	switch t.Method {
	case "merge":
		if len(result.Parents) != 2 || first != i.Base || result.Parents[1].GetSHA() != i.Head {
			return evidence.Fail, merge, ""
		}
	case "squash":
		if len(result.Parents) != 1 || first != i.Base || merge == i.Head {
			return evidence.Fail, merge, ""
		}
	case "rebase":
		if len(result.Parents) != 1 {
			return evidence.Fail, merge, ""
		}
		var series github.CommitsComparison
		if get("compare/"+i.Base+"..."+merge, &series) != nil {
			return evidence.Unknown, merge, ""
		}
		if series.GetStatus() != "ahead" || series.GetAheadBy() != pr.GetCommits() || series.GetBehindBy() != 0 || series.GetBaseCommit().GetSHA() != i.Base || len(series.Commits) != pr.GetCommits() {
			return evidence.Fail, merge, ""
		}
		previous := i.Base
		for _, c := range series.Commits {
			if c == nil || len(c.Parents) != 1 || c.Parents[0].GetSHA() != previous || !validSHA(c.GetSHA()) {
				return evidence.Fail, merge, ""
			}
			previous = c.GetSHA()
		}
		if previous != merge {
			return evidence.Fail, merge, ""
		}
	}
	// The PR pins the provider result. Check it is still reachable from
	// the current exact target, even after subsequent ordinary pushes.
	var ref github.Reference
	if get("git/ref/heads/"+url.PathEscape(t.BranchName), &ref) != nil {
		return evidence.Unknown, merge, ""
	}
	tip := ref.GetObject().GetSHA()
	if ref.GetRef() != t.Ref() || ref.GetObject().GetType() != "commit" || !validSHA(tip) {
		return evidence.Fail, merge, ""
	}
	if tip != merge {
		var cmp github.CommitsComparison
		if get("compare/"+merge+"..."+tip, &cmp) != nil {
			return evidence.Unknown, merge, tip
		}
		if cmp.GetStatus() != "ahead" || cmp.GetBehindBy() != 0 || cmp.GetAheadBy() < 1 || cmp.GetBaseCommit().GetSHA() != merge {
			return evidence.Fail, merge, tip
		}
	}
	return evidence.Pass, merge, tip
}
