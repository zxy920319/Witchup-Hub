// Package evidence defines the append-only evidence and provider boundaries.
// Verification adapters are bound by the server, never selected by a report.
package evidence

import (
	"context"
	"time"
)

type Dimension string

const (
	ContextAcknowledged Dimension = "context_acknowledged"
	Integration         Dimension = "integration"
	Checks              Dimension = "checks"
	Acceptance          Dimension = "acceptance"
	Deployment          Dimension = "deployment"
	Runtime             Dimension = "runtime"
)

type ReportSource string

const (
	AgentReport       ReportSource = "agent_report"
	LocalTest         ReportSource = "local_test_report"
	OwnerConfirmation ReportSource = "owner_confirmation"
	LegacyRecord      ReportSource = "legacy_record"
)

type Outcome string

const (
	Pass    Outcome = "pass"
	Fail    Outcome = "fail"
	Unknown Outcome = "unknown"
)

type Subject struct {
	ProjectID, TicketID, ExecutionID string
	SnapshotID, SnapshotSHA256       string
	RepositoryID                     string
	ConfigurationRevision            uint64
	Ref, Commit                      string
}

type Observation struct {
	Dimension                 Dimension
	Subject                   Subject
	ObservedAt                time.Time
	Digest                    string
	ArtifactRef, SupersedesID string
	IntegratedSHA             string `json:",omitempty"`
	PolicyRevision            uint64 `json:",omitempty"`
	Outcome                   Outcome
}

type Report struct {
	ID          string
	Source      ReportSource
	ActorID     string
	Observation Observation
}

type Verification struct {
	Provider, ExternalID string
	Observation          Observation
}

// ProviderVerifier produces independently observed evidence for a server-bound
// subject. Reports cannot supply this result directly.
type ProviderVerifier interface {
	Verify(ctx context.Context, subject Subject, dimension Dimension) (Verification, error)
}

// Store implementations append immutable observations. Replays of the same
// identity and payload return the original result, and conflicting replays fail.
type Store interface {
	AppendReport(ctx context.Context, report Report) error
	AppendVerification(ctx context.Context, id string, verification Verification) error
}
