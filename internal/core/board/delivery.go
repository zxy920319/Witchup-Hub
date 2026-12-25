package board

import (
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/zxy920319/WuMode-Hub/internal/core/executioncontext"
)

type DeliveryDimension string

const (
	Review      DeliveryDimension = "review"
	Integration DeliveryDimension = "integration"
	Deployment  DeliveryDimension = "deployment"
	Runtime     DeliveryDimension = "runtime"
)

// DeliveryTarget identifies the repository configuration at observation time.
type DeliveryTarget struct {
	RepositoryID, Branch string
	Revision             uint64
}

func deliveryTarget(repo *executioncontext.Repository) DeliveryTarget {
	if repo == nil {
		return DeliveryTarget{}
	}
	return DeliveryTarget{repo.ID, repo.IntegrationBranch, repo.ConfigurationRevision}
}

type DeliveryInput struct {
	// OwnerTarget is the explicit repository tuple for a separate, manual
	// decision on a completed result. Execution reports cannot set it.
	OwnerTarget                               DeliveryTarget
	ID, ExecutionID, CompletionID, SnapshotID string
	Dimension                                 DeliveryDimension
	State, Commit, Evidence, Reason           string
	At                                        time.Time
}
type DeliveryRecord struct {
	DeliveryInput
	ActorID, SessionID, Source string
	Target                     DeliveryTarget
}
type DeliveryView struct {
	Review, Integration, Deployment, Runtime DeliveryRecord
	Current                                  bool
	Validity                                 string
}

func (p *Project) DeliveryHistory(ticketID string) ([]DeliveryRecord, error) {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	if _, ok := p.tickets[ticketID]; !ok {
		return nil, ErrNotFound
	}
	return slices.Clone(p.work.delivery[ticketID]), nil
}

func (p *Project) checkDelivery(ticket Ticket, run Execution, in DeliveryInput) error {
	if p.details.Archived || p.ticketVisible(ticket) != nil {
		return ErrArchived
	}
	if !hasText(in.ID) || strings.TrimSpace(in.Evidence) == "" || len(in.Evidence) > 200000 || len(in.Reason) > 20000 || in.At.IsZero() || in.At.Before(run.StartedAt) {
		return ErrInvalid
	}
	if p.work.deliveryIDs[in.ID] {
		return ErrVersion
	}
	if (in.Commit != "" || ticket.Kind == Code && in.Dimension != Review) && !executioncontext.ValidObjectID(in.Commit) {
		return ErrInvalid
	}
	return nil
}

// Reports are attributable observations, including from the original session
// after it ended. They never authorize a merge or owner acceptance.
func (p *Project) ReportDelivery(actor Actor, in DeliveryInput) error {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	run, ok := p.work.executions[in.ExecutionID]
	if !ok {
		return ErrNotFound
	}
	t := p.tickets[run.Binding.TicketID]
	r := DeliveryRecord{DeliveryInput: in}
	switch {
	case hasText(actor.OwnerID) && actor.SessionID == "":
		r.ActorID, r.Source = actor.OwnerID, "owner_reported"
	case actor.OwnerID == "" && actor.SessionID != "" && actor.SessionID == run.Binding.SessionID:
		r.ActorID, r.SessionID, r.Source = run.ActorID, actor.SessionID, "session_reported"
	default:
		return ErrForbidden
	}
	if err := p.checkDelivery(t, run, in); err != nil {
		return err
	}
	if in.OwnerTarget != (DeliveryTarget{}) || in.CompletionID != "" || in.Reason != "" || in.SnapshotID != "" && in.SnapshotID != run.AcknowledgedSnapshotID {
		return ErrInvalid
	}
	switch in.Dimension {
	case Integration:
		if in.State != "reported_merged" && in.State != "not_merged" {
			return ErrInvalid
		}
		snap, err := p.work.contexts.Snapshot(t.ID, run.AcknowledgedSnapshotID)
		if err != nil {
			return err
		}
		var ctx executioncontext.Content
		if err := json.Unmarshal(snap.CanonicalJSON, &ctx); err != nil {
			return err
		}
		r.Target = deliveryTarget(ctx.Repository)
		if t.Kind == Code && r.Target.RepositoryID != run.Workspace.RepositoryID {
			return ErrInvalid
		}
	case Deployment:
		if in.State != "reported_deployed" && in.State != "not_deployed" {
			return ErrInvalid
		}
	case Runtime:
		if in.State != "observed_running" && in.State != "observed_stopped" {
			return ErrInvalid
		}
	default:
		return ErrInvalid
	}
	r.SnapshotID = run.AcknowledgedSnapshotID
	p.appendDelivery(t, r)
	return nil
}

func (p *Project) appendDelivery(t Ticket, r DeliveryRecord) {
	r.At = r.At.UTC()
	p.work.deliveryIDs[r.ID] = true
	p.work.delivery[t.ID] = append(p.work.delivery[t.ID], r)
	// Unrelated historical reports must not invalidate an active review.
	if r.Source != "owner_confirmed" && p.work.executions[r.ExecutionID].State != ExecutionActive {
		done := p.work.completions[t.CompletionID]
		if done.ExecutionID != r.ExecutionID || done.Result.ResultCommit != r.Commit {
			p.record(Event{ObjectID: t.ID, Action: "delivery." + r.Source, Reason: r.ID})
			return
		}
	}
	p.saveExecutionTicket(t, "delivery."+r.Source, r.ID)
}

// ConfirmDelivery binds an authenticated owner's decision to one active
// execution or immutable completion. Current is resolved by the server.
func (p *Project) ConfirmDelivery(match TicketMatch, actor Actor, in DeliveryInput, current executioncontext.Content) error {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	if !hasText(actor.OwnerID) || actor.SessionID != "" {
		return ErrForbidden
	}
	t, err := p.matchTicket(match)
	if err != nil {
		return err
	}
	if in.OwnerTarget != (DeliveryTarget{}) && (in.Dimension != Integration || in.CompletionID == "" || in.SnapshotID != "" || in.Commit == "") {
		return ErrInvalid
	}
	if (in.ExecutionID == "") == (in.CompletionID == "") {
		return ErrInvalid
	}
	if in.CompletionID != "" {
		done, ok := p.work.completions[in.CompletionID]
		if !ok || done.TicketID != t.ID {
			return ErrNotFound
		}
		if in.Dimension == Integration && in.OwnerTarget == (DeliveryTarget{}) && in.SnapshotID != done.SnapshotID {
			return executioncontext.ErrStale
		}
		if in.At.Before(done.SubmittedAt) || in.Commit != "" && in.Commit != done.Result.ResultCommit {
			return ErrInvalid
		}
		in.ExecutionID, in.Commit = done.ExecutionID, done.Result.ResultCommit
	}
	run, ok := p.work.executions[in.ExecutionID]
	if !ok || run.Binding.TicketID != t.ID {
		return ErrNotFound
	}
	if in.CompletionID == "" && run.State != ExecutionActive {
		return ErrExecutionEnded
	}
	if err := p.checkDelivery(t, run, in); err != nil {
		return err
	}
	if (in.State == "rejected" || in.State == "revoked") && !hasText(in.Reason) {
		return ErrInvalid
	}
	r := DeliveryRecord{DeliveryInput: in, ActorID: actor.OwnerID, Source: "owner_confirmed"}
	if in.Dimension != Integration && in.SnapshotID != "" {
		return ErrInvalid
	}
	switch in.Dimension {
	case Review:
		if in.CompletionID == "" || in.State != "accepted" && in.State != "rejected" {
			return ErrInvalid
		}
		if in.State == "rejected" {
			if t.State != Done || t.CompletionID != in.CompletionID {
				return ErrAssignmentChanged
			}
			p.reopen(&t)
			p.invalidate("Review rejected for "+in.CompletionID+": "+in.Reason, t.ParentID)
		}
	case Integration:
		if in.Commit == "" || in.State != "confirmed_merged" && in.State != "revoked" {
			return ErrInvalid
		}
		if err := p.checkContext(t, current); err != nil {
			return err
		}
		r.Target = deliveryTarget(current.Repository)
		if in.OwnerTarget != (DeliveryTarget{}) {
			// An explicit new decision never transfers the original Git receipt.
			if in.OwnerTarget != r.Target || r.Target.Revision == 0 || !hasText(r.Target.Branch) {
				return executioncontext.ErrStale
			}
		} else if err := p.work.contexts.RequireAcknowledged(run.Binding, current, in.SnapshotID); err != nil {
			return err
		}
		if r.Target.RepositoryID == "" || r.Target.RepositoryID != run.Workspace.RepositoryID {
			return executioncontext.ErrStale
		}
		if in.CompletionID != "" && in.CompletionID == t.CompletionID && in.State != "confirmed_merged" {
			for id := t.ParentID; id != ""; id = p.tickets[id].ParentID {
				if p.tickets[id].CompletionGate == Merged {
					p.invalidate("Integration revoked for "+in.CompletionID+": "+in.Reason, id)
					break
				}
			}
		}
	case Runtime:
		if in.CompletionID == "" || in.State != "observed_running" && in.State != "observed_stopped" && in.State != "revoked" {
			return ErrInvalid
		}
	case Validity:
		if in.CompletionID == "" || !hasText(in.Reason) {
			return ErrInvalid
		}
		switch in.State {
		case "unknown", "valid", "review_required", "reverted", "regressed", "superseded":
		default:
			return ErrInvalid
		}
	case Deployment:
		if in.State != "confirmed_deployed" && in.State != "revoked" {
			return ErrInvalid
		}
	default:
		return ErrInvalid
	}
	p.appendDelivery(t, r)
	return nil
}

func (p *Project) Delivery(ticketID, completionID string, repo *executioncontext.Repository) (DeliveryView, error) {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	done, ok := p.work.completions[completionID]
	if !ok || done.TicketID != ticketID {
		return DeliveryView{}, ErrNotFound
	}
	return p.deliveryView(done, deliveryTarget(repo)), nil
}

func (p *Project) deliveryView(done Completion, target DeliveryTarget) DeliveryView {
	t := p.tickets[done.TicketID]
	v := DeliveryView{Current: t.State == Done && t.CompletionID == done.ID, Validity: "unknown"}
	v.Review.State = "not_requested"
	if done.ReviewRequested {
		v.Review.State = "pending"
	}
	v.Integration.State, v.Deployment.State, v.Runtime.State = "unknown", "unknown", "unknown"
	verified := done.IntegrationVerified && done.IntegrationTarget == target
	reports := map[DeliveryDimension]DeliveryRecord{}
	confirmations := map[DeliveryDimension]DeliveryRecord{}
	for _, r := range p.work.delivery[t.ID] {
		if r.ExecutionID != done.ExecutionID || r.Commit != done.Result.ResultCommit || r.CompletionID != "" && r.CompletionID != done.ID {
			continue
		}
		if r.Dimension == Integration && r.Target != target {
			continue
		}
		if r.Dimension == Validity && (r.Source == "owner_confirmed" || r.Source == "reconciliation") {
			v.Validity = r.State
			continue
		}
		if r.Source == "owner_confirmed" {
			confirmations[r.Dimension] = r
			// A later manual confirmation cannot revive an invalidated Git receipt.
			if r.Dimension == Integration && r.State == "revoked" {
				verified = false
			}
		} else {
			reports[r.Dimension] = r
		}
	}
	for dim, field := range map[DeliveryDimension]*DeliveryRecord{Review: &v.Review, Deployment: &v.Deployment, Integration: &v.Integration, Runtime: &v.Runtime} {
		if report, ok := reports[dim]; ok {
			*field = report
		}
		if decision, ok := confirmations[dim]; ok && decision.State != "revoked" {
			*field = decision
		}
	}
	if verified {
		v.Integration = DeliveryRecord{
			Source: "git_verified", Target: target,
			DeliveryInput: DeliveryInput{
				Dimension: Integration, State: "confirmed_merged", Commit: done.Result.ResultCommit,
				ExecutionID: done.ExecutionID, CompletionID: done.ID, SnapshotID: done.SnapshotID, At: done.SubmittedAt,
			},
		}
	}
	if done.IntegrationVerified && target != (DeliveryTarget{}) && done.IntegrationTarget != target || v.Review.State == "rejected" || confirmations[Integration].State == "revoked" {
		v.Validity = "review_required"
	}
	return v
}
