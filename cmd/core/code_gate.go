package main

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/zxy920319/witchup/internal/adapters/githubapp"
	db "github.com/zxy920319/witchup/internal/adapters/postgres"
	"github.com/zxy920319/witchup/internal/core/repository"
	"github.com/zxy920319/witchup/internal/remote"
	"slices"
	"strings"
	"time"
)

type codeCheckout struct {
	Repo   int64  `json:"github_id"`
	Branch string `json:"branch"`
	Target string `json:"target_branch"`
	Base   string `json:"base_commit"`
	Path   string `json:"checkout"`
	Dirty  *bool  `json:"dirty"`
}

var errVerifyDelivery = errors.New("delivery requires provider verification")

type deliveryCheck struct {
	children       []string
	binding        repository.Binding
	branch, target string
	verified       bool
	deadline       time.Time
}

// Called only after ExecuteOnce has released its connection and request lock.
func (s *ownerServer) verifyDelivery(ctx context.Context, check *deliveryCheck, merges []remote.Merge) error {
	check.deadline = time.Now().Add(8 * time.Second)
	ctx, cancel := context.WithDeadline(ctx, check.deadline)
	defer cancel()
	for _, m := range merges {
		err := s.github.VerifyMerged(ctx, githubapp.PRSource{Remote: check.binding.Remote, Number: m.PR}, check.branch, check.target, m.Head, m.Result)
		if errors.Is(err, githubapp.ErrInvalid) {
			return db.ErrInvalidCommand
		}
		if err != nil {
			return err
		}
	}
	for _, child := range check.children {
		if err := s.github.VerifyAncestor(ctx, check.binding.Remote, child, merges[len(merges)-1].Head); err != nil {
			if errors.Is(err, githubapp.ErrInvalid) {
				return db.ErrInvalidCommand
			}
			return err
		}
	}
	check.verified = true
	return ctx.Err()
}

func (s *ownerServer) codeGate(check *deliveryCheck, ctx context.Context, q *db.Queries, t db.RemoteContextParams, r db.Requirements, action string, in remote.Request, sid uuid.UUID) (*db.VerifiedDelivery, error) {
	b, err := q.CurrentBinding(ctx, t.WorkspaceID, t.ProjectID)
	if errors.Is(err, repository.ErrUnbound) {
		return nil, db.ErrInvalidCommand
	}
	if err != nil {
		return nil, err
	}
	if r.Ticket.Gate != "merged" {
		return nil, db.ErrInvalidCommand
	}
	branch, target := r.Ticket.Branch, r.Ticket.Target
	if target == "" {
		target = r.Inherited
	}
	if target == "" {
		target = b.Branch
	}
	if !repository.ValidBranch(branch) || !repository.ValidBranch(target) || branch == target || action != "complete" && len(in.Merges) > 0 {
		return nil, db.ErrInvalidCommand
	}
	if action == "claim" {
		return nil, nil
	}
	if !r.Leaf {
		if action != "complete" || in.Execution != uuid.Nil || r.Ready == nil || !*r.Ready || len(in.Merges) == 0 || len(in.Merges) > 10 || strings.TrimSpace(in.Summary) == "" || len(in.Summary) > 2048 {
			return nil, db.ErrInvalidCommand
		}
		commits, err := q.GroupCommits(ctx, t, b.Remote.ID, branch)
		if err != nil {
			return nil, err
		}
		if check.verified && !slices.Equal(check.children, commits) {
			return nil, pgx.ErrNoRows
		}
		check.children = commits
	} else {
		raw := in.Workspace
		if action == "complete" {
			e, err := q.GetExecution(ctx, db.GetExecutionParams{WorkspaceID: t.WorkspaceID, ProjectID: t.ProjectID, ID: in.Execution})
			if err != nil {
				return nil, err
			}
			if e.SessionID != sid || e.TicketID != t.ID || e.State != "active" || !r.Check(in.Summary, in.Evidence) || len(in.Merges) == 0 || len(in.Merges) > 10 {
				return nil, db.ErrInvalidCommand
			}
			if _, err = q.CheckRun(ctx, t, sid, in.Execution, in.Snapshot); err != nil {
				return nil, err
			}
			raw = e.WorkspaceReport
		}
		var c codeCheckout
		if json.Unmarshal(raw, &c) != nil || c.Repo != b.Remote.ID || c.Branch != branch || action == "start" && c.Target != target || !shaPattern.MatchString(c.Base) || strings.Trim(c.Base, "0") == "" || strings.TrimSpace(c.Path) == "" || c.Dirty == nil || *c.Dirty {
			return nil, db.ErrInvalidCommand
		}
		if action == "start" {
			return nil, nil
		}
	}
	seen := map[int64]bool{}
	for i, m := range in.Merges {
		if len(m.Contribution) > 2048 || strings.ContainsRune(m.Contribution, 0) {
			return nil, db.ErrInvalidCommand
		}
		if strings.TrimSpace(m.Contribution) == "" {
			in.Merges[i].Contribution = in.Summary
		}
		if seen[m.PR] || m.PR <= 0 {
			return nil, db.ErrInvalidCommand
		}
		seen[m.PR] = true
	}
	if !check.verified {
		check.binding, check.branch, check.target = b, branch, target
		return nil, errVerifyDelivery
	}
	if b != check.binding || branch != check.branch || target != check.target {
		return nil, pgx.ErrNoRows
	}
	if time.Now().After(check.deadline) {
		return nil, context.DeadlineExceeded
	}
	data, _ := json.Marshal(in.Merges)
	return &db.VerifiedDelivery{Branch: branch, BindingRevision: b.Revision, Snapshot: in.Snapshot.String(), Repository: b.Remote.ID, Target: target, Merges: data, Result: in.Merges[len(in.Merges)-1].Result}, nil
}
