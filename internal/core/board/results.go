package board

import (
	"slices"
	"strings"
	"time"

	"github.com/zxy920319/WuMode-Hub/internal/core/executioncontext"
)

type CompletionGate string

const (
	WorkCompleted CompletionGate = "work_completed"
	Merged        CompletionGate = "merged"
)

type ResultStatus string

const (
	Passed ResultStatus = "pass"
	Failed ResultStatus = "fail"
	NotRun ResultStatus = "not_run"
)

type AcceptanceResult struct {
	ID       string
	Status   ResultStatus
	Evidence string
}

type TestResult struct {
	Command, Evidence string
	Status            ResultStatus
	ObservedAt        time.Time
}

type Result struct {
	Body, Handoff                          string
	Artifacts                              []string
	RepositoryID, BaseCommit, ResultCommit string
	ChangedPaths                           []string
	Tests                                  []TestResult
	Unverified                             []string
}

type Submission struct {
	ID, SnapshotID, Summary string
	ReviewRequested         bool
	Acceptance              []AcceptanceResult
	Result                  Result
	SubmittedAt             time.Time
}

type Completion struct {
	Decision Decision
	Submission
	TicketID, ExecutionID, SessionID, ActorID string
	TaskVersion, AssignmentEpoch              uint64
	IntegrationVerified                       bool
	IntegrationTarget                         DeliveryTarget
}

// CompletionEvidence resolves actual Owner acceptance or verified integration
// for this exact subject. The server supplies it separately from a submission.
type CompletionEvidence interface {
	RequireOwnerAcceptance(completion Completion, criterionIDs []string) error
	RequireIntegration(completion Completion, repository executioncontext.Repository) error
}

// Bound both slice storage and text before allocating validation maps or copies.
func (s Submission) withinLimits() bool {
	const maxItems = 4096
	r := s.Result
	if len(s.Acceptance) > maxItems || len(r.Artifacts) > maxItems || len(r.ChangedPaths) > maxItems || len(r.Tests) > maxItems || len(r.Unverified) > maxItems {
		return false
	}
	remaining := 1 << 20
	consume := func(fields ...string) bool {
		for _, field := range fields {
			if len(field) > remaining {
				return false
			}
			remaining -= len(field)
		}
		return true
	}
	if !consume(s.ID, s.SnapshotID, s.Summary, r.Body, r.Handoff, r.RepositoryID, r.BaseCommit, r.ResultCommit) {
		return false
	}
	for _, items := range [][]string{r.Artifacts, r.ChangedPaths, r.Unverified} {
		for _, item := range items {
			if !consume(item) {
				return false
			}
		}
	}
	for _, a := range s.Acceptance {
		if !consume(a.ID, a.Evidence, string(a.Status)) {
			return false
		}
	}
	for _, test := range r.Tests {
		if !consume(test.Command, test.Evidence, string(test.Status)) {
			return false
		}
	}
	return true
}

func (p *Project) Complete(match ExecutionMatch, actor Actor, submission Submission, current executioncontext.Content, evidence CompletionEvidence) (Completion, error) {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	run, ticket, err := p.activeExecution(match, actor, false)
	if err != nil {
		return Completion{}, err
	}
	if ticket.State != InProgress || run.Blockage.unresolved() || !submission.withinLimits() || !hasText(submission.ID) ||
		!hasText(submission.Summary) || submission.SubmittedAt.IsZero() || submission.SubmittedAt.Before(run.StartedAt) {
		return Completion{}, ErrInvalid
	}
	for _, peer := range p.work.executions {
		if peer.Binding.TicketID == ticket.ID && peer.State == ExecutionActive && submission.SubmittedAt.Before(peer.StartedAt) {
			return Completion{}, ErrInvalid
		}
	}
	if _, exists := p.work.completions[submission.ID]; exists {
		return Completion{}, ErrVersion
	}
	if err := p.requireAcknowledged(run, ticket, submission.SnapshotID, current); err != nil {
		return Completion{}, err
	}
	human, err := validateAcceptance(current.Ticket.Definition.Acceptance, submission.Acceptance)
	if err != nil {
		return Completion{}, err
	}
	if !validResult(ticket.Kind, run.Workspace, submission.Result) {
		return Completion{}, ErrInvalid
	}
	submission.SubmittedAt = submission.SubmittedAt.UTC()
	completed := Completion{
		Submission: submission, TicketID: ticket.ID, ExecutionID: run.Binding.ID,
		SessionID: run.Binding.SessionID, ActorID: run.ActorID,
		TaskVersion: ticket.TaskVersion, AssignmentEpoch: ticket.AssignmentEpoch,
	}
	completed = cloneCompletion(completed)
	preset := Research
	if ticket.Kind == Code {
		preset = CodeDelivery
	}
	policy := p.policy(preset)
	completed.Decision.Policy = policy
	bound := ticket.Kind == Code && current.Repository != nil && current.Repository.GitHubID != ""
	if bound || len(human) != 0 || ticket.CompletionGate == Merged {
		// Evidence adapters may read the board or wait for external services.
		// Revalidate the subject after reacquiring the lock.
		if err := p.verifyEvidence(completed, human, ticket, current, evidence); err != nil {
			return Completion{}, err
		}
		if err := p.checkPolicy(&completed, current.Repository, evidence); err != nil {
			return Completion{}, err
		}
		if p.policy(preset) != policy {
			return Completion{}, ErrVersion
		}
		latest, _, err := p.activeExecution(match, actor, false)
		if err != nil {
			return Completion{}, err
		}
		if _, exists := p.work.completions[completed.ID]; exists || latest.Version != run.Version {
			return Completion{}, ErrVersion
		}
		if err := p.requireAcknowledged(latest, ticket, completed.SnapshotID, current); err != nil {
			return Completion{}, err
		}
		completed.IntegrationVerified = bound || ticket.CompletionGate == Merged
		if completed.IntegrationVerified {
			completed.IntegrationTarget = deliveryTarget(current.Repository)
		}
	}
	if !bound && ticket.CompletionGate != Merged && len(human) == 0 {
		if err := p.checkPolicy(&completed, current.Repository, evidence); err != nil {
			return Completion{}, err
		}
	}
	p.work.completions[completed.ID] = completed
	run.State, run.EndedAt = ExecutionCompleted, completed.SubmittedAt
	run.Version++
	p.work.executions[run.Binding.ID] = run
	ticket.State, ticket.Column, ticket.CompletionID = Done, DoneColumn, completed.ID
	for _, peer := range p.work.executions {
		if peer.Binding.TicketID == ticket.ID && peer.State == ExecutionActive {
			p.stop(peer, ticket, "Ticket completed by another participant", false, completed.SubmittedAt)
		}
	}
	p.saveExecutionTicket(ticket, "execution.completed", completed.Summary)
	p.invalidate("Child completed: "+completed.ID, ticket.ParentID)
	return cloneCompletion(completed), nil
}

func (p *Project) Completion(ticketID, id string) (Completion, error) {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	completion, ok := p.work.completions[id]
	if !ok || completion.TicketID != ticketID {
		return Completion{}, ErrNotFound
	}
	return cloneCompletion(completion), nil
}

func cloneCompletion(value Completion) Completion {
	value.Decision.EvidenceIDs = slices.Clone(value.Decision.EvidenceIDs)
	value.Acceptance = slices.Clone(value.Acceptance)
	value.Result.Artifacts = slices.Clone(value.Result.Artifacts)
	value.Result.ChangedPaths = slices.Clone(value.Result.ChangedPaths)
	value.Result.Tests = slices.Clone(value.Result.Tests)
	value.Result.Unverified = slices.Clone(value.Result.Unverified)
	return value
}

func validateAcceptance(criteria []executioncontext.Criterion, results []AcceptanceResult) ([]string, error) {
	if len(criteria) == 0 || len(criteria) != len(results) {
		return nil, ErrInvalid
	}
	byID := make(map[string]AcceptanceResult, len(results))
	for _, item := range results {
		if !hasText(item.ID) || !hasText(item.Evidence) || !validStatus(item.Status) {
			return nil, ErrInvalid
		}
		byID[item.ID] = item
	}
	var human []string
	for _, criterion := range criteria {
		item, found := byID[criterion.ID]
		if !found || (criterion.Required && item.Status != Passed) {
			return nil, ErrInvalid
		}
		delete(byID, criterion.ID)
		if criterion.Required && criterion.Verification == "human" {
			human = append(human, criterion.ID)
		}
	}
	return human, nil
}

func validResult(kind Kind, workspace executioncontext.Workspace, result Result) bool {
	if !hasText(result.Handoff) || len(result.Body) > 200000 {
		return false
	}
	for _, artifact := range result.Artifacts {
		if !hasText(artifact) {
			return false
		}
	}
	for _, test := range result.Tests {
		if !hasText(test.Command) || !hasText(test.Evidence) || !validStatus(test.Status) || test.ObservedAt.IsZero() {
			return false
		}
	}
	if kind == General {
		return strings.TrimSpace(result.Body) != "" || len(result.Artifacts) != 0
	}
	if result.RepositoryID != workspace.RepositoryID || result.BaseCommit != workspace.BaseCommit ||
		!executioncontext.ValidObjectID(result.ResultCommit) || len(result.ChangedPaths) == 0 || len(result.Tests) == 0 {
		return false
	}
	for _, path := range result.ChangedPaths {
		segments := strings.Split(strings.ReplaceAll(path, "\\", "/"), "/")
		if !hasText(path) || strings.ContainsAny(path, ":\x00") || segments[0] == "" || slices.Contains(segments, "..") {
			return false
		}
	}
	return true
}

func validStatus(status ResultStatus) bool {
	return status == Passed || status == Failed || status == NotRun
}

// Called with the project locked. Restore the lock even if an adapter panics.
func (p *Project) verifyEvidence(completed Completion, human []string, ticket Ticket, current executioncontext.Content, evidence CompletionEvidence) error {
	p.work.mu.Unlock()
	defer p.work.mu.Lock()
	if len(human) != 0 {
		if evidence == nil {
			return ErrHumanReviewRequired
		}
		if err := evidence.RequireOwnerAcceptance(cloneCompletion(completed), human); err != nil {
			return err
		}
	}
	if ticket.CompletionGate == Merged {
		if evidence == nil || current.Repository == nil {
			return ErrMergeConfirmationRequired
		}
		repository := *current.Repository
		repository.Aliases = slices.Clone(repository.Aliases)
		if err := evidence.RequireIntegration(cloneCompletion(completed), repository); err != nil {
			return err
		}
	}
	return nil
}
