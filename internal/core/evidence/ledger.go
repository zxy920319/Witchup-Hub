package evidence

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/zxy920319/WuMode-Hub/internal/core/repository"
)

const (
	ProviderVerified   ReportSource = "provider_verified"
	RuntimeObservation ReportSource = "runtime_observation"
)

var (
	ErrInvalid = errors.New("INVALID_EVIDENCE")
	ErrReplay  = errors.New("EVIDENCE_ID_CONFLICT")
	digest     = regexp.MustCompile("^[0-9a-f]{64}$")
	commit     = regexp.MustCompile("^[0-9a-f]{40}([0-9a-f]{24})?$")
)

// Entry is a read model. Only the authenticated server binds an actor,
// subject and verifier. Neither the source nor the subject of a provider
// result comes from a report.
type Entry struct {
	Report
	ExternalID string
	RecordedAt time.Time
}

func (o Observation) Validate() error {
	s := o.Subject
	if s.ProjectID == "" || s.TicketID == "" || s.SnapshotID == "" || !digest.MatchString(s.SnapshotSHA256) || !digest.MatchString(o.Digest) || o.ObservedAt.IsZero() {
		return ErrInvalid
	}
	switch o.Outcome {
	case Pass, Fail, Unknown:
	default:
		return ErrInvalid
	}
	switch o.Dimension {
	case Integration, Checks:
		if s.RepositoryID == "" {
			return ErrInvalid
		}
	case ContextAcknowledged, Acceptance, Deployment, Runtime:
	default:
		return ErrInvalid
	}
	if s.RepositoryID != "" || s.ConfigurationRevision != 0 || s.Ref != "" || s.Commit != "" {
		if s.RepositoryID == "" || s.ConfigurationRevision == 0 || !strings.HasPrefix(s.Ref, "refs/heads/") || !repository.ValidBranch(strings.TrimPrefix(s.Ref, "refs/heads/")) || !commit.MatchString(s.Commit) || strings.Trim(s.Commit, "0") == "" {
			return ErrInvalid
		}
	}
	return nil
}

// Ledger binds the verifier at server startup. Callers reporting local
// results have no path to select owner or provider provenance.
type Ledger struct {
	store    Store
	verifier ProviderVerifier
}

func New(s Store, v ProviderVerifier) Ledger { return Ledger{s, v} }
func (l Ledger) Report(ctx context.Context, actor string, subject Subject, r Report) error {
	if r.Source != AgentReport && r.Source != LocalTest || r.ActorID != actor || actor == "" || r.Observation.Subject != subject || r.ID == "" {
		return ErrInvalid
	}
	if err := r.Observation.Validate(); err != nil {
		return err
	}
	return l.store.AppendReport(ctx, r)
}
func (l Ledger) Verify(ctx context.Context, id string, s Subject, d Dimension) error {
	if l.verifier == nil || id == "" || d != Checks && d != Integration {
		return ErrInvalid
	}
	v, err := l.verifier.Verify(ctx, s, d)
	if err != nil {
		return err
	}
	if v.Provider == "" || v.ExternalID == "" || v.Observation.Dimension != d || v.Observation.Subject != s {
		return ErrInvalid
	}
	if err = v.Observation.Validate(); err != nil {
		return err
	}
	return l.store.AppendVerification(ctx, id, v)
}

// Legacy is a projection of immutable import data. Preserve the digest
// and reference, never infer a verified outcome from legacy payloads.
type Legacy struct {
	Collection       string
	Ordinal          int
	SourceID, Digest string
}

func (Legacy) Source() ReportSource { return LegacyRecord }
func (Legacy) Outcome() Outcome     { return Unknown }
