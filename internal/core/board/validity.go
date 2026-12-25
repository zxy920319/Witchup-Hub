package board

import (
	"time"

	"github.com/zxy920319/WuMode-Hub/internal/core/executioncontext"
)

const Validity DeliveryDimension = "validity"

type ChangeKind string

const (
	OrdinaryCommit      ChangeKind = "commit"
	ExplicitRevert      ChangeKind = "revert"
	HistoryRewrite      ChangeKind = "rewrite"
	ConfigurationChange ChangeKind = "configuration"
)

// CanonicalChange comes from reconciliation, never from an agent report.
// RevertedSHA is the exact integrated result identified by the reconciler,
// which can differ from the original reviewed SHA after a squash.
type CanonicalChange struct {
	ID, TicketID, CompletionID, RevertedSHA, Tip, Reference string
	Kind                                                    ChangeKind
	Target                                                  DeliveryTarget
	At                                                      time.Time
}

// ObserveChange adds a review signal only. An ordinary commit, even one
// following a revert, is not a new verdict on the completed work.
func (p *Project) ObserveChange(change CanonicalChange) error {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	done, ok := p.work.completions[change.CompletionID]
	if !ok || done.TicketID != change.TicketID || !done.IntegrationVerified {
		return ErrNotFound
	}
	if change.At.Before(done.SubmittedAt) || !executioncontext.ValidObjectID(change.Tip) || change.Target != done.IntegrationTarget {
		return ErrInvalid
	}
	switch change.Kind {
	case OrdinaryCommit:
		return nil
	case ExplicitRevert:
		if !executioncontext.ValidObjectID(change.RevertedSHA) {
			return ErrInvalid
		}
		sha := done.Decision.IntegratedSHA
		if sha == "" {
			sha = done.Result.ResultCommit
		}
		if change.RevertedSHA != sha {
			return nil
		}
	case HistoryRewrite, ConfigurationChange:
	default:
		return ErrInvalid
	}
	in := DeliveryInput{ID: change.ID, ExecutionID: done.ExecutionID, CompletionID: done.ID, SnapshotID: done.SnapshotID, Dimension: Validity, State: "review_required", Commit: done.Result.ResultCommit, Evidence: change.Reference, Reason: string(change.Kind) + " " + change.Tip + " " + change.RevertedSHA, At: change.At}
	ticket := p.tickets[done.TicketID]
	if err := p.checkDelivery(ticket, p.work.executions[done.ExecutionID], in); err != nil {
		return err
	}
	p.appendDelivery(ticket, DeliveryRecord{DeliveryInput: in, Source: "reconciliation", Target: change.Target})
	return nil
}
