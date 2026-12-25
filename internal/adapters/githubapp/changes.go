package githubapp

import (
	"context"
	"github.com/google/go-github/v93/github"
	"github.com/zxy920319/WuMode-Hub/internal/core/repository"
)

// Changes compares a trusted checkpoint with a freshly verified mirror tip.
// Do not advance the checkpoint on incomplete responses or failed persistence.
func (a *App) Changes(ctx context.Context, b repository.Binding, previous string, f Freshness) ([]repository.Change, error) {
	if b.Validate() != nil || f.Stale || f.Success.IsZero() || !validSHA(previous) || !validSHA(f.SHA) {
		return nil, ErrInvalid
	}
	if f.SHA == previous {
		return nil, nil
	}
	remote, err := a.Repository(ctx, b.Remote.ID)
	if err != nil {
		return nil, err
	}
	if remote != b.Remote {
		return nil, ErrDenied
	}
	get := func(path string, out any) error { return a.get(ctx, remote.ID, "repos/"+remote.FullName+"/"+path, out) }
	var cmp github.CommitsComparison
	if err = get("compare/"+previous+"..."+f.SHA, &cmp); err != nil {
		return nil, err
	}
	if cmp.GetBaseCommit().GetSHA() != previous {
		return nil, ErrInvalid
	}
	switch cmp.GetStatus() {
	case "behind", "diverged":
		return []repository.Change{{SHA: f.SHA, Rewrite: true}}, nil
	case "ahead":
	default:
		return nil, ErrInvalid
	}
	if cmp.GetAheadBy() != len(cmp.Commits) || len(cmp.Commits) == 0 || cmp.Commits[len(cmp.Commits)-1].GetSHA() != f.SHA {
		return nil, ErrInvalid
	}
	// Follow only first parents. Side-branch commits entered through their
	// merge and must not generate a separate warning per PR commit.
	bySHA := map[string]*github.RepositoryCommit{}
	for _, c := range cmp.Commits {
		if c == nil || !validSHA(c.GetSHA()) {
			return nil, ErrInvalid
		}
		bySHA[c.GetSHA()] = c
	}
	var result []repository.Change
	for tip := f.SHA; tip != previous; {
		c := bySHA[tip]
		if c == nil || len(c.Parents) == 0 {
			return nil, ErrInvalid
		}
		delete(bySHA, tip)
		var prs []*github.PullRequest
		if err = get("commits/"+tip+"/pulls", &prs); err != nil {
			return nil, err
		}
		item := repository.Change{SHA: tip}
		for _, pr := range prs {
			if pr != nil && pr.GetNumber() > 0 && pr.MergedAt != nil && pr.GetBase().GetRepo().GetID() == remote.ID && pr.GetBase().GetRef() == b.Branch && pr.GetMergeCommitSHA() == tip {
				item.PR = pr.GetNumber()
				break
			}
		}
		result = append(result, item)
		tip = c.Parents[0].GetSHA()
	}
	return result, nil
}
