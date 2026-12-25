package board

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/zxy920319/WuMode-Hub/internal/core/evidence"
	"github.com/zxy920319/WuMode-Hub/internal/core/executioncontext"
)

var ErrPolicy = errors.New("COMPLETION_EVIDENCE_REQUIRED")

type Preset string

const (
	CodeDelivery Preset = "code"
	Research     Preset = "research"
)

type Policy struct {
	Preset   Preset
	Revision uint64
}
type Decision struct {
	IntegratedSHA  string
	Policy         Policy
	EvidenceIDs    []string
	AcceptedDigest string
	CompletedAt    time.Time
}

// The project configuration service publishes revisions. Completed tickets
// retain their policy value. An in-flight evaluation cannot straddle a change.
func (p *Project) PublishPolicy(next Policy) error {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	if next.Preset != CodeDelivery && next.Preset != Research {
		return ErrInvalid
	}
	if next.Revision != p.policy(next.Preset).Revision+1 || next.Revision == 0 {
		return ErrVersion
	}
	if p.policies == nil {
		p.policies = make(map[Preset]Policy)
	}
	p.policies[next.Preset] = next
	return nil
}
func (p *Project) policy(kind Preset) Policy {
	if value, ok := p.policies[kind]; ok {
		return value
	}
	return Policy{kind, 1}
}

// CompletionEntries reads the entire server-side ticket ledger. It must
// never be populated from the submitter's choice of evidence IDs.
type CompletionEntries interface {
	Entries(subject evidence.Subject) ([]evidence.Entry, error)
}

func SubmissionDigest(s Submission) string {
	data, _ := json.Marshal(s)
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

func evaluate(policy Policy, s evidence.Subject, submission Submission, entries []evidence.Entry) (Decision, error) {
	receipt := Decision{Policy: policy, AcceptedDigest: SubmissionDigest(submission), CompletedAt: submission.SubmittedAt}
	if policy.Revision == 0 {
		return Decision{}, ErrPolicy
	}
	if policy.Preset == Research {
		if !hasText(submission.Result.Body) && len(submission.Result.Artifacts) == 0 {
			return Decision{}, ErrPolicy
		}
		return receipt, nil
	}
	if policy.Preset != CodeDelivery || s.ExecutionID == "" || s.Commit != submission.Result.ResultCommit || s.SnapshotID != submission.SnapshotID || s.RepositoryID != submission.Result.RepositoryID {
		return Decision{}, ErrPolicy
	}
	for _, dimension := range []evidence.Dimension{evidence.Integration, evidence.Checks, evidence.Acceptance} {
		var chosen evidence.Entry
		for _, e := range entries {
			o := e.Observation
			if o.Subject != s || o.Dimension != dimension {
				continue
			}
			if dimension == evidence.Acceptance {
				if e.Source != evidence.OwnerConfirmation {
					continue
				}
			} else if e.Source != evidence.ProviderVerified || e.ActorID != "github" {
				continue
			}
			if !chosen.RecordedAt.IsZero() && e.RecordedAt.Equal(chosen.RecordedAt) {
				return Decision{}, ErrPolicy
			}
			if e.RecordedAt.After(chosen.RecordedAt) {
				chosen = e
			}
		}
		o := chosen.Observation
		if chosen.ID == "" || chosen.ActorID == "" || o.Outcome != evidence.Pass || o.Validate() != nil {
			return Decision{}, ErrPolicy
		}
		if dimension != evidence.Integration && o.PolicyRevision != policy.Revision {
			return Decision{}, ErrPolicy
		}
		if dimension == evidence.Acceptance && o.Digest != receipt.AcceptedDigest {
			return Decision{}, ErrPolicy
		}
		if dimension == evidence.Integration {
			receipt.IntegratedSHA = o.IntegratedSHA
		}
		receipt.EvidenceIDs = append(receipt.EvidenceIDs, chosen.ID)
	}
	return receipt, nil
}

func (p *Project) checkPolicy(c *Completion, repo *executioncontext.Repository, adapter CompletionEvidence) error {
	if c.Decision.Policy.Preset == Research {
		decision, err := evaluate(c.Decision.Policy, evidence.Subject{}, c.Submission, nil)
		c.Decision = decision
		return err
	}
	if repo == nil {
		return ErrPolicy
	}
	if repo.GitHubID == "" {
		c.Decision = Decision{}
		return nil
	} // historical unbound repositories use the original gate
	reader, ok := adapter.(CompletionEntries)
	if !ok {
		return ErrPolicy
	}
	snap, err := p.work.contexts.Snapshot(c.TicketID, c.SnapshotID)
	if err != nil {
		return err
	}
	subject := evidence.Subject{ProjectID: p.details.ID, TicketID: c.TicketID, ExecutionID: c.ExecutionID, SnapshotID: c.SnapshotID, SnapshotSHA256: snap.SHA256, RepositoryID: repo.ID, ConfigurationRevision: repo.ConfigurationRevision, Ref: "refs/heads/" + repo.IntegrationBranch, Commit: c.Result.ResultCommit}
	p.work.mu.Unlock()
	defer p.work.mu.Lock()
	entries, err := reader.Entries(subject)
	if err != nil {
		return err
	}
	decision, err := evaluate(c.Decision.Policy, subject, c.Submission, entries)
	c.Decision = decision
	return err
}
