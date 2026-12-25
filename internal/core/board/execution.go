package board

import (
	"slices"
	"strings"
	"time"

	"github.com/zxy920319/WuMode-Hub/internal/core/executioncontext"
)

type ExecutionState string

const (
	ExecutionActive    ExecutionState = "active"
	ExecutionHandedOff ExecutionState = "handed_off"
	ExecutionStopped   ExecutionState = "stopped"
	ExecutionCompleted ExecutionState = "completed"
)

type Execution struct {
	Binding                                   executioncontext.Execution
	ActorID                                   string
	State                                     ExecutionState
	Version                                   uint64
	InitialSnapshotID, AcknowledgedSnapshotID string
	Workspace                                 executioncontext.Workspace
	StartedAt, EndedAt                        time.Time
	EndReason                                 string
	Handoff                                   Handoff
	Blockage                                  Blockage
}

type Blockage struct {
	Reason, UnblockCondition, NextStep string
	BlockedAt, ResolvedAt              time.Time
}

func (b Blockage) unresolved() bool {
	return !b.BlockedAt.IsZero() && b.ResolvedAt.IsZero()
}

type WorkspaceReport struct {
	executioncontext.Workspace
	Dependencies []DependencyCheck
}

type DependencyCheck struct {
	TicketID, CompletionID, ClosureID, Evidence string
	Included                                    bool
}

type ExecutionMatch struct {
	ID                             string
	TicketVersion, AssignmentEpoch uint64
}

type Progress struct {
	ID, Summary, NextStep, SnapshotID string
	RecordedAt                        time.Time
	ContextStale                      bool
}

func (p *Project) Start(match TicketMatch, actor Actor, id, snapshotID string, current executioncontext.Content, report WorkspaceReport, at time.Time) (Execution, error) {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	ticket, err := p.matchTicket(match)
	if err != nil {
		return Execution{}, err
	}
	if err := p.executable(ticket); err != nil {
		return Execution{}, err
	}
	if ticket.State != Todo && ticket.State != InProgress {
		return Execution{}, ErrActiveExecution
	}
	if _, exists := p.work.executions[id]; exists {
		return Execution{}, ErrActiveExecution
	}
	actorID, err := p.participant(ticket, actor)
	if err != nil {
		return Execution{}, err
	}
	for _, existing := range p.work.executions {
		if existing.State == ExecutionActive && existing.Binding.TicketID == ticket.ID && existing.Binding.SessionID == actor.SessionID {
			return Execution{}, ErrActiveExecution
		}
	}
	if err := p.checkContext(ticket, current); err != nil {
		return Execution{}, err
	}
	if err := p.checkWorkspace(ticket, id, report, current.Dependencies); err != nil {
		return Execution{}, err
	}
	binding := executioncontext.Execution{ID: id, TicketID: ticket.ID, SessionID: actor.SessionID, AssignmentEpoch: ticket.AssignmentEpoch}
	ack, err := p.work.contexts.Begin(binding, current, snapshotID, report.Workspace, at)
	if err != nil {
		return Execution{}, err
	}
	run := Execution{
		Binding: binding, ActorID: actorID, State: ExecutionActive, Version: 1,
		InitialSnapshotID: ack.SnapshotID, AcknowledgedSnapshotID: ack.SnapshotID,
		Workspace: ack.Workspace, StartedAt: ack.RecordedAt,
	}
	p.work.executions[id] = run
	ticket.State, ticket.Column = InProgress, ProgressColumn
	p.saveExecutionTicket(ticket, "execution.started", "")
	p.startAncestors(ticket.ParentID)
	return run, nil
}

func (p *Project) participant(ticket Ticket, actor Actor) (string, error) {
	if actor.SessionID == "" {
		if actor.OwnerID != "" && ticket.PrimarySessionID == "" && ticket.AssigneeID == actor.OwnerID {
			return actor.OwnerID, nil
		}
		return "", ErrForbidden
	}
	session, err := p.activeSession(actor.SessionID)
	if err != nil {
		return "", err
	}
	if ticket.AssigneeID == "" || !p.work.participants[ticket.ID][session.ID] {
		return "", ErrForbidden
	}
	return session.ActorID, nil
}

func (p *Project) checkWorkspace(ticket Ticket, executionID string, report WorkspaceReport, dependencies []executioncontext.Dependency) error {
	workspace := report.Workspace
	if !hasText(workspace.ChecksSummary) {
		return ErrInvalid
	}
	for _, dependency := range dependencies {
		if !slices.ContainsFunc(report.Dependencies, func(check DependencyCheck) bool {
			return check.TicketID == dependency.TicketID && matchesDependency(dependency, check.CompletionID, check.ClosureID) && check.Included && hasText(check.Evidence)
		}) {
			return ErrDependencyNotDone
		}
	}
	for id, other := range p.work.executions {
		if id == executionID || other.State != ExecutionActive {
			continue
		}
		if workspace.Mode != "logical" && other.Workspace.Mode != "logical" &&
			workspace.Host == other.Workspace.Host && workspace.Label == other.Workspace.Label {
			return executioncontext.ErrWorkspaceBusy
		}
		if workspace.RepositoryID != "" && workspace.Branch != "" && other.Binding.TicketID != ticket.ID &&
			workspace.RepositoryID == other.Workspace.RepositoryID && workspace.Branch == other.Workspace.Branch {
			return executioncontext.ErrWorkspaceBusy
		}
	}
	return nil
}

func (p *Project) Execution(id string) (Execution, error) {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	run, ok := p.work.executions[id]
	if !ok {
		return Execution{}, ErrNotFound
	}
	return run, nil
}

func (p *Project) activeExecution(match ExecutionMatch, actor Actor, ending bool) (Execution, Ticket, error) {
	run, exists := p.work.executions[match.ID]
	if !exists {
		return Execution{}, Ticket{}, ErrNotFound
	}
	if run.State != ExecutionActive {
		return Execution{}, Ticket{}, ErrExecutionEnded
	}
	ticket, err := p.matchTicket(TicketMatch{ID: run.Binding.TicketID, Version: match.TicketVersion, AssignmentEpoch: match.AssignmentEpoch})
	if err != nil {
		return Execution{}, Ticket{}, err
	}
	if run.Binding.AssignmentEpoch != ticket.AssignmentEpoch {
		return Execution{}, Ticket{}, ErrAssignmentChanged
	}
	if err := p.executable(ticket); err != nil {
		return Execution{}, Ticket{}, err
	}
	if ending && actor.OwnerID != "" && actor.SessionID == "" {
		return run, ticket, nil
	}
	actorID, err := p.participant(ticket, actor)
	if err != nil {
		return Execution{}, Ticket{}, err
	}
	if run.Binding.SessionID != actor.SessionID || run.ActorID != actorID {
		return Execution{}, Ticket{}, ErrForbidden
	}
	return run, ticket, nil
}

func (p *Project) Acknowledge(match ExecutionMatch, actor Actor, snapshotID string, current executioncontext.Content, report WorkspaceReport, at time.Time) (Execution, error) {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	run, ticket, err := p.activeExecution(match, actor, false)
	if err != nil {
		return Execution{}, err
	}
	if at.Before(run.StartedAt) || (ticket.State != InProgress && ticket.State != Blocked) {
		return Execution{}, ErrInvalid
	}
	if err := p.checkContext(ticket, current); err != nil {
		return Execution{}, err
	}
	if err := p.checkWorkspace(ticket, run.Binding.ID, report, current.Dependencies); err != nil {
		return Execution{}, err
	}
	ack, err := p.work.contexts.Acknowledge(run.Binding, current, snapshotID, report.Workspace, at)
	if err != nil {
		return Execution{}, err
	}
	if ack.SnapshotID == run.AcknowledgedSnapshotID && ack.Workspace == run.Workspace {
		return run, nil
	}
	run.AcknowledgedSnapshotID, run.Workspace = ack.SnapshotID, ack.Workspace
	run.Version++
	p.work.executions[run.Binding.ID] = run
	p.saveExecutionTicket(ticket, "execution.context_acknowledged", "")
	return run, nil
}

func (p *Project) ReportProgress(match ExecutionMatch, actor Actor, report Progress, current executioncontext.Content) (Progress, error) {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	run, ticket, err := p.activeExecution(match, actor, false)
	if err != nil {
		return Progress{}, err
	}
	if !hasText(report.ID) || !hasText(report.Summary) || len(report.NextStep) > 20000 ||
		report.RecordedAt.IsZero() || report.RecordedAt.Before(run.StartedAt) {
		return Progress{}, ErrInvalid
	}
	history := p.work.progress[run.Binding.ID]
	for _, entry := range history {
		if entry.ID == report.ID {
			if entry.Summary != report.Summary || entry.NextStep != report.NextStep {
				return Progress{}, ErrVersion
			}
			return entry, nil
		}
	}
	report.SnapshotID, report.RecordedAt = run.AcknowledgedSnapshotID, report.RecordedAt.UTC()
	report.ContextStale = p.requireAcknowledged(run, ticket, report.SnapshotID, current) != nil
	p.work.progress[run.Binding.ID] = append(history, report)
	run.Version++
	p.work.executions[run.Binding.ID] = run
	p.record(Event{ObjectID: ticket.ID, Action: "execution.progress_reported"})
	return report, nil
}

func (p *Project) ExecutionProgress(id string) ([]Progress, error) {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	if _, ok := p.work.executions[id]; !ok {
		return nil, ErrNotFound
	}
	return slices.Clone(p.work.progress[id]), nil
}

func (p *Project) Block(match ExecutionMatch, actor Actor, blockage Blockage) error {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	run, ticket, err := p.activeExecution(match, actor, false)
	if err != nil {
		return err
	}
	if !hasText(blockage.Reason) || !hasText(blockage.UnblockCondition) || !hasText(blockage.NextStep) ||
		blockage.BlockedAt.IsZero() || blockage.BlockedAt.Before(run.StartedAt) || (ticket.State != InProgress && ticket.State != Blocked) {
		return ErrInvalid
	}
	blockage.BlockedAt, blockage.ResolvedAt = blockage.BlockedAt.UTC(), time.Time{}
	run.Blockage = blockage
	run.Version++
	p.work.executions[run.Binding.ID] = run
	ticket.State = Blocked
	p.saveExecutionTicket(ticket, "execution.blocked", blockage.Reason)
	return nil
}

func (p *Project) Resume(match ExecutionMatch, actor Actor, snapshotID string, current executioncontext.Content, at time.Time) error {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	run, ticket, err := p.activeExecution(match, actor, false)
	if err != nil {
		return err
	}
	if !run.Blockage.unresolved() || at.Before(run.Blockage.BlockedAt) || ticket.State != Blocked {
		return ErrInvalid
	}
	if err := p.requireAcknowledged(run, ticket, snapshotID, current); err != nil {
		return err
	}
	run.Blockage.ResolvedAt = at.UTC()
	run.Version++
	p.work.executions[run.Binding.ID] = run
	ticket.State = p.runningState(ticket.ID)
	p.saveExecutionTicket(ticket, "execution.resumed", "")
	return nil
}

func (p *Project) Stop(match ExecutionMatch, actor Actor, reason string, clearAssignment bool, at time.Time) error {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	run, ticket, err := p.activeExecution(match, actor, true)
	if err != nil {
		return err
	}
	if !hasText(reason) || at.IsZero() || at.Before(run.StartedAt) {
		return ErrInvalid
	}
	p.stop(run, ticket, reason, clearAssignment, at)
	return nil
}

type Handoff struct {
	Summary, NextStep, Reason string
	TargetSessionID           string
}

// Handoff releases the only active execution on a ticket. An authenticated
// owner may assign the receiving session; an agent may release its own work.
func (p *Project) Handoff(match ExecutionMatch, actor Actor, handoff Handoff, at time.Time) error {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	run, ticket, err := p.activeExecution(match, actor, true)
	if err != nil {
		return err
	}
	if !hasText(handoff.Summary) || !hasText(handoff.NextStep) || !hasText(handoff.Reason) ||
		at.IsZero() || at.Before(run.StartedAt) || (ticket.State != InProgress && ticket.State != Blocked) {
		return ErrInvalid
	}
	for id, other := range p.work.executions {
		if id != run.Binding.ID && other.State == ExecutionActive && other.Binding.TicketID == ticket.ID {
			return ErrActiveExecution
		}
	}
	var target Session
	if handoff.TargetSessionID != "" {
		if actor.OwnerID == "" || actor.SessionID != "" {
			return ErrForbidden
		}
		target, err = p.activeSession(handoff.TargetSessionID)
		if err != nil {
			return err
		}
	}
	run.State, run.EndedAt, run.EndReason = ExecutionHandedOff, at.UTC(), handoff.Reason
	run.Handoff = handoff
	run.Version++
	p.work.executions[run.Binding.ID] = run
	ticket.State, ticket.Column = Todo, TodoColumn
	ticket.AssignmentEpoch++
	ticket.AssigneeID, ticket.PrimarySessionID = target.ActorID, target.ID
	delete(p.work.participants, ticket.ID)
	if target.ID != "" {
		p.linkSession(ticket.ID, target.ID)
	}
	p.saveExecutionTicket(ticket, "execution.handed_off", handoff.Reason)
	return nil
}

func (p *Project) stop(run Execution, ticket Ticket, reason string, clearAssignment bool, at time.Time) {
	run.State, run.EndedAt, run.EndReason = ExecutionStopped, at.UTC(), reason
	run.Version++
	p.work.executions[run.Binding.ID] = run
	if ticket.State == Done || ticket.State == Cancelled {
		p.record(Event{ObjectID: ticket.ID, Action: "execution.participant_ended", Reason: reason})
		return
	}
	if p.ticketHasActive(ticket.ID) {
		ticket.State = p.runningState(ticket.ID)
	} else {
		ticket.State, ticket.Column = Todo, TodoColumn
		ticket.AssignmentEpoch++
		primary := p.work.sessions[ticket.PrimarySessionID]
		if clearAssignment || !primary.EndedAt.IsZero() {
			ticket.AssigneeID, ticket.PrimarySessionID = "", ""
			delete(p.work.participants, ticket.ID)
		}
	}
	p.saveExecutionTicket(ticket, "execution.stopped", reason)
}

func (p *Project) ticketHasActive(ticketID string) bool {
	for _, run := range p.work.executions {
		if run.Binding.TicketID == ticketID && run.State == ExecutionActive {
			return true
		}
	}
	return false
}

func (p *Project) runningState(ticketID string) State {
	for _, run := range p.work.executions {
		if run.Binding.TicketID == ticketID && run.State == ExecutionActive && run.Blockage.unresolved() {
			return Blocked
		}
	}
	return InProgress
}

func (p *Project) requireAcknowledged(run Execution, ticket Ticket, snapshotID string, current executioncontext.Content) error {
	if err := p.checkContext(ticket, current); err != nil {
		return err
	}
	return p.work.contexts.RequireAcknowledged(run.Binding, current, snapshotID)
}

func hasText(value string) bool {
	return strings.TrimSpace(value) != "" && len(value) <= 20000
}
