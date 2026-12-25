package board

import (
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/zxy920319/WuMode-Hub/internal/core/executioncontext"
)

var (
	ErrAssignmentChanged         = executioncontext.ErrAssignmentChanged
	ErrForbidden                 = errors.New("FORBIDDEN")
	ErrParentNotExecutable       = errors.New("PARENT_NOT_EXECUTABLE")
	ErrDependencyNotDone         = errors.New("DEPENDENCY_NOT_DONE")
	ErrExecutionEnded            = errors.New("EXECUTION_ENDED")
	ErrMergeConfirmationRequired = errors.New("MERGE_CONFIRMATION_REQUIRED")
	ErrHumanReviewRequired       = errors.New("HUMAN_REVIEW_REQUIRED")
)

type Session struct {
	ID, ActorID        string
	StartedAt, EndedAt time.Time
}

// Actor is an authenticated owner or an authenticated project session. Resolve
// credentials and operation scopes with the authority policy before calling.
type Actor struct {
	OwnerID, SessionID string
}

type TicketMatch struct {
	ID                       string
	Version, AssignmentEpoch uint64
}

type lifecycle struct {
	mu           sync.Mutex
	contexts     *executioncontext.Ledger
	sessions     map[string]Session
	participants map[string]map[string]bool
	executions   map[string]Execution
	progress     map[string][]Progress
	completions  map[string]Completion
	closures     map[string]Closure
	delivery     map[string][]DeliveryRecord
	deliveryIDs  map[string]bool
}

func newLifecycle(ledger *executioncontext.Ledger) lifecycle {
	return lifecycle{
		contexts: ledger, sessions: make(map[string]Session),
		participants: make(map[string]map[string]bool),
		executions:   make(map[string]Execution),
		progress:     make(map[string][]Progress),
		completions:  make(map[string]Completion),
		closures:     make(map[string]Closure),
		delivery:     make(map[string][]DeliveryRecord),
		deliveryIDs:  make(map[string]bool),
	}
}

// RegisterSession registers a server-authorized collaboration session in this
// project. The collaboration provider owns native thread and credential state.
func (p *Project) RegisterSession(id, actorID string, at time.Time) (Session, error) {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	if p.details.Archived {
		return Session{}, ErrArchived
	}
	if strings.TrimSpace(id) == "" || strings.TrimSpace(actorID) == "" || at.IsZero() {
		return Session{}, ErrInvalid
	}
	if _, exists := p.work.sessions[id]; exists {
		return Session{}, ErrVersion
	}
	session := Session{ID: id, ActorID: actorID, StartedAt: at.UTC()}
	p.work.sessions[id] = session
	p.record(Event{ObjectID: id, Action: "session.registered"})
	return session, nil
}

func (p *Project) activeSession(id string) (Session, error) {
	session, ok := p.work.sessions[id]
	if !ok {
		return Session{}, ErrNotFound
	}
	if !session.EndedAt.IsZero() {
		return Session{}, ErrExecutionEnded
	}
	return session, nil
}

func (p *Project) Session(id string) (Session, error) {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	session, ok := p.work.sessions[id]
	if !ok {
		return Session{}, ErrNotFound
	}
	return session, nil
}

func (p *Project) EndSession(actor Actor, id string, at time.Time) error {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	if actor.OwnerID == "" && actor.SessionID != id {
		return ErrForbidden
	}
	session, ok := p.work.sessions[id]
	if !ok {
		return ErrNotFound
	}
	if !session.EndedAt.IsZero() {
		return nil
	}
	if at.IsZero() || at.Before(session.StartedAt) {
		return ErrInvalid
	}
	for _, run := range p.work.executions {
		if run.Binding.SessionID == id && run.State == ExecutionActive && at.Before(run.StartedAt) {
			return ErrInvalid
		}
	}
	session.EndedAt = at.UTC()
	p.work.sessions[id] = session
	for _, run := range p.work.executions {
		if run.Binding.SessionID == id && run.State == ExecutionActive {
			p.stop(run, p.tickets[run.Binding.TicketID], "Session ended", true, at)
		}
	}
	for _, ticket := range p.tickets {
		if ticket.PrimarySessionID == id && !p.ticketHasActive(ticket.ID) && ticket.State != Done && ticket.State != Cancelled {
			ticket.AssigneeID, ticket.PrimarySessionID = "", ""
			delete(p.work.participants, ticket.ID)
			ticket.AssignmentEpoch++
			p.saveExecutionTicket(ticket, "ticket.assignment_released", "")
		}
	}
	p.record(Event{ObjectID: id, Action: "session.ended"})
	return nil
}

// CaptureContext takes server-resolved current requirements. The adapter must
// read them in the same transaction used for the board and lifecycle command.
func (p *Project) CaptureContext(current executioncontext.Content, at time.Time) (executioncontext.Snapshot, error) {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	ticket, err := p.ticket(current.Ticket.ID)
	if err != nil {
		return executioncontext.Snapshot{}, err
	}
	if err := p.checkContext(ticket, current); err != nil {
		return executioncontext.Snapshot{}, err
	}
	return p.work.contexts.Capture(current, at)
}

// Claim is a compare-and-set on the ticket version and assignment epoch.
// Another session can join an existing assignment with a freshly read version.
func (p *Project) Claim(match TicketMatch, sessionID, snapshotID string, current executioncontext.Content) (Ticket, error) {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	ticket, err := p.matchTicket(match)
	if err != nil {
		return Ticket{}, err
	}
	session, err := p.activeSession(sessionID)
	if err != nil {
		return Ticket{}, err
	}
	if err := p.executable(ticket); err != nil {
		return Ticket{}, err
	}
	if ticket.State != Todo && ticket.State != InProgress {
		return Ticket{}, ErrActiveExecution
	}
	if err := p.checkContext(ticket, current); err != nil {
		return Ticket{}, err
	}
	if err := p.work.contexts.RequireCurrent(current, snapshotID); err != nil {
		return Ticket{}, err
	}
	if p.work.participants[ticket.ID][session.ID] && ticket.AssigneeID != "" {
		return ticket, nil
	}
	if ticket.AssigneeID == "" {
		ticket.AssigneeID, ticket.PrimarySessionID = session.ActorID, session.ID
		ticket.AssignmentEpoch++
	} else if ticket.PrimarySessionID == "" {
		return Ticket{}, ErrAssignmentChanged
	}
	p.linkSession(ticket.ID, session.ID)
	return p.saveExecutionTicket(ticket, "ticket.claimed", ""), nil
}

// AssignOwner is called only with the authenticated owner identity.
func (p *Project) AssignOwner(match TicketMatch, ownerID string) (Ticket, error) {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	ticket, err := p.matchTicket(match)
	if err != nil {
		return Ticket{}, err
	}
	if err := p.executable(ticket); err != nil {
		return Ticket{}, err
	}
	if strings.TrimSpace(ownerID) == "" || ticket.State != Todo || p.ticketHasActive(ticket.ID) {
		return Ticket{}, ErrInvalid
	}
	if ticket.AssigneeID == ownerID && ticket.PrimarySessionID == "" {
		return ticket, nil
	}
	ticket.AssigneeID, ticket.PrimarySessionID = ownerID, ""
	ticket.AssignmentEpoch++
	delete(p.work.participants, ticket.ID)
	return p.saveExecutionTicket(ticket, "ticket.assigned", ""), nil
}

func (p *Project) linkSession(ticketID, sessionID string) {
	if p.work.participants[ticketID] == nil {
		p.work.participants[ticketID] = make(map[string]bool)
	}
	p.work.participants[ticketID][sessionID] = true
}

func (p *Project) matchTicket(match TicketMatch) (Ticket, error) {
	ticket, err := p.ticket(match.ID)
	if err != nil {
		return Ticket{}, err
	}
	if ticket.AssignmentEpoch != match.AssignmentEpoch {
		return Ticket{}, ErrAssignmentChanged
	}
	if ticket.Version != match.Version {
		return Ticket{}, ErrVersion
	}
	return ticket, nil
}

func (p *Project) executable(ticket Ticket) error {
	if p.details.Archived {
		return ErrArchived
	}
	if err := p.ticketVisible(ticket); err != nil {
		return err
	}
	for parent := ticket.ParentID; parent != ""; parent = p.tickets[parent].ParentID {
		if p.tickets[parent].State == Cancelled {
			return ErrInvalidScope
		}
	}
	for _, child := range p.tickets {
		if child.ParentID == ticket.ID {
			return ErrParentNotExecutable
		}
	}
	return nil
}

func (p *Project) checkContext(ticket Ticket, current executioncontext.Content) error {
	contextTicket := current.Ticket
	var sessionID, parentID string
	if contextTicket.SessionID != nil {
		sessionID = *contextTicket.SessionID
	}
	if contextTicket.ParentTicketID != nil {
		parentID = *contextTicket.ParentTicketID
	}
	if contextTicket.ID != ticket.ID || contextTicket.Key != ticket.Key ||
		contextTicket.Type != string(ticket.Kind) || contextTicket.TaskVersion != ticket.TaskVersion ||
		contextTicket.AssignmentEpoch != ticket.AssignmentEpoch || sessionID != ticket.PrimarySessionID ||
		parentID != ticket.ParentID || !slices.Equal(contextTicket.Definition.DependsOnIDs, ticket.DependsOn) {
		return executioncontext.ErrStale
	}
	// An improvement carries its original acceptance and scope into execution.
	// Description and dependencies use the editable ticket fields.
	if action, ok := p.reviews.actions[ticket.ID]; ok {
		expected, actual := action.Definition, contextTicket.Definition
		if actual.Description != ticket.Description || !slices.Equal(expected.Acceptance, actual.Acceptance) ||
			!slices.Equal(expected.Scope, actual.Scope) || !slices.Equal(expected.OutOfScope, actual.OutOfScope) ||
			!slices.Equal(expected.SpecIDs, actual.SpecIDs) || !slices.Equal(expected.ResourceScopes, actual.ResourceScopes) {
			return executioncontext.ErrStale
		}
	}
	ancestorID := ticket.ParentID
	for _, ancestor := range slices.Backward(current.Ancestors) {
		parent, exists := p.tickets[ancestorID]
		if !exists || parent.ID != ancestor.TicketID || parent.TaskVersion != ancestor.TaskVersion {
			return executioncontext.ErrStale
		}
		ancestorID = parent.ParentID
	}
	if ancestorID != "" || len(current.Dependencies) != len(ticket.DependsOn) {
		return executioncontext.ErrStale
	}
	seen := make(map[string]bool, len(ticket.DependsOn))
	for _, dependency := range current.Dependencies {
		dep := p.tickets[dependency.TicketID]
		if !slices.Contains(ticket.DependsOn, dependency.TicketID) || seen[dependency.TicketID] ||
			dep.State != Done || dep.Archived || !matchesDependency(dependency, dep.CompletionID, dep.ClosureID) || (dep.ClosureID != "" && !dep.ClosureValid) {
			return ErrDependencyNotDone
		}
		seen[dependency.TicketID] = true
	}
	return nil
}

func (p *Project) saveExecutionTicket(ticket Ticket, action, reason string) Ticket {
	return p.saveTicketTransition(ticket, action, reason, "")
}

func (p *Project) saveTicketTransition(ticket Ticket, action, reason, unblock string) Ticket {
	before := p.tickets[ticket.ID]
	if before.Column != ticket.Column || before.State != ticket.State {
		ticket.Position = p.nextTicketPosition(ticket, ticket.ID)
	}
	ticket.Version++
	p.tickets[ticket.ID] = ticket
	p.record(Event{ObjectID: ticket.ID, Action: action, BeforeState: before.State, State: ticket.State, Reason: strings.TrimSpace(reason), UnblockCondition: strings.TrimSpace(unblock)})
	ticket.DependsOn = slices.Clone(ticket.DependsOn)
	return ticket
}
