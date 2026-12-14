package main

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"github.com/zxy920319/witchup/internal/adapters/githubapp"
	db "github.com/zxy920319/witchup/internal/adapters/postgres"
	"github.com/zxy920319/witchup/internal/core/repository"
	"github.com/zxy920319/witchup/internal/remote"
	"strings"
)

type codeCheckout struct {
	Repo   int64  `json:"github_id"`
	Branch string `json:"branch"`
	Target string `json:"target_branch"`
	Base   string `json:"base_commit"`
	Path   string `json:"checkout"`
	Dirty  *bool  `json:"dirty"`
}

func (s *ownerServer) codeGate(ctx context.Context, q *db.Queries, t db.RemoteContextParams, r db.Requirements, action string, in remote.Request, sid uuid.UUID) (*db.VerifiedDelivery, error) {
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
		err = s.github.VerifyMerged(ctx, githubapp.PRSource{Remote: b.Remote, Number: m.PR}, branch, target, m.Head, m.Result)
		if errors.Is(err, githubapp.ErrInvalid) {
			return nil, db.ErrInvalidCommand
		}
		if err != nil {
			return nil, err
		}
	}
	data, _ := json.Marshal(in.Merges)
	return &db.VerifiedDelivery{Repository: b.Remote.ID, Target: target, Merges: data, Result: in.Merges[len(in.Merges)-1].Result}, nil
}
