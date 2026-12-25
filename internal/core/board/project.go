// Package board defines project classification, ticket hierarchy and quick-capture rules.
// Project methods synchronize access to the aggregate. Do not copy a Project.
package board

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode/utf16"

	"github.com/zxy920319/WuMode-Hub/internal/core/executioncontext"
	"github.com/zxy920319/WuMode-Hub/internal/core/repository"
)

var (
	ErrNotFound        = executioncontext.ErrNotFound
	ErrArchived        = errors.New("ARCHIVED")
	ErrInvalid         = errors.New("VALIDATION_FAILED")
	ErrInvalidScope    = errors.New("INVALID_SCOPE")
	ErrCycle           = errors.New("DEPENDENCY_CYCLE")
	ErrActiveExecution = errors.New("ACTIVE_EXECUTION")
	ErrCapability      = errors.New("CAPABILITY_UNAVAILABLE")
	ErrVersion         = errors.New("VERSION_MISMATCH")
)

const maxDepth = 8

type State string

const (
	Todo       State = "todo"
	InProgress State = "in_progress"
	Done       State = "done"
	Blocked    State = "blocked"
	Cancelled  State = "cancelled"
	Backlog    State = "backlog"
)

type Column string

const (
	TodoColumn     Column = "todo"
	ProgressColumn Column = "in_progress"
	DoneColumn     Column = "done"
)

type Kind string

const (
	Code    Kind = "code"
	General Kind = "general"
)

type Details struct {
	ID, Key, Name, Description string
	DefaultKind                Kind
	Archived                   bool
	Version                    uint64
}

type Classification struct {
	ID, ParentID, Title string
	Position            int64
	Archived            bool
	Version             uint64
}

type Ticket struct {
	WorkBranch                   string
	ID, Key, Title, Description  string
	ParentID, ClassificationID   string
	Kind                         Kind
	State                        State
	Column                       Column
	Position                     int64
	Archived, ClosureValid       bool
	Version, TaskVersion         uint64
	AssignmentEpoch              uint64
	AssigneeID, PrimarySessionID string
	CompletionID, ClosureID      string
	CompletionGate               CompletionGate
	DependsOn                    []string
}

type Idea struct {
	ID, Title, Text, TicketID string
}

type Event struct {
	ObjectID, Action, BeforeParent, ParentID, Reason, UnblockCondition string
	BeforeState, State                                                 State
	Archived                                                           bool
}

type Project struct {
	policies        map[Preset]Policy
	details         Details
	classifications map[string]Classification
	tickets         map[string]Ticket
	ideas           map[string]Idea
	events          []Event
	nextNumber      uint64
	work            lifecycle
	reviews         reviewLog
}

func NewProject(id, key, name string, defaultKind Kind) (*Project, error) {
	if id == "" || !validKey(key) || !validName(name) || !validKind(defaultKind) {
		return nil, ErrInvalid
	}
	return &Project{
		details:         Details{ID: id, Key: key, Name: name, DefaultKind: defaultKind, Version: 1},
		classifications: map[string]Classification{}, tickets: map[string]Ticket{},
		ideas: map[string]Idea{}, nextNumber: 1,
		events:  []Event{{ObjectID: id, Action: "project.created"}},
		work:    newLifecycle(executioncontext.NewLedger()),
		reviews: newReviewLog(),
	}, nil
}

func (p *Project) Details() Details {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	return p.details
}

func (p *Project) History() []Event {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	return slices.Clone(p.events)
}

func (p *Project) UpdateProject(expected uint64, name, description string, archived bool) error {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()

	if p.details.Version != expected {
		return ErrVersion
	}
	if p.details.Archived && (archived || name != p.details.Name || description != p.details.Description) {
		return ErrArchived
	}
	if !validName(name) {
		return ErrInvalid
	}
	if archived && p.hasActiveOrProgress(func(Ticket) bool { return true }) {
		return ErrActiveExecution
	}
	p.details.Name, p.details.Description, p.details.Archived = name, description, archived
	p.record(Event{ObjectID: p.details.ID, Action: "project.updated", Archived: archived})
	return nil
}

func (p *Project) Classification(id string) (Classification, error) {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()

	n, ok := p.classifications[id]
	if !ok {
		return Classification{}, ErrNotFound
	}
	return n, nil
}

func (p *Project) SaveClassification(n Classification, expected uint64) error {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()

	if p.details.Archived {
		return ErrArchived
	}
	if n.ID == "" || !validName(n.Title) {
		return ErrInvalid
	}
	old, exists := p.classifications[n.ID]
	if old.Version != expected {
		return ErrVersion
	}
	if !exists && n.Archived {
		return ErrInvalid
	}
	if old.Archived && (n.Archived || n.ParentID != old.ParentID || n.Title != old.Title || n.Position != old.Position) {
		return ErrArchived
	}
	if exists {
		if err := p.classificationVisible(old.ParentID); err != nil {
			return err
		}
	}
	if err := p.classificationVisible(n.ParentID); err != nil {
		return err
	}
	if exists && (old.ParentID != n.ParentID || old.Archived != n.Archived || old.Position != n.Position) &&
		p.hasActiveOrProgress(func(t Ticket) bool { return p.inClassification(t.ClassificationID, n.ID) }) {
		return ErrActiveExecution
	}
	if !exists && n.Position == 0 {
		for _, other := range p.classifications {
			if other.ParentID == n.ParentID {
				n.Position = max(n.Position, other.Position)
			}
		}
		n.Position += 1024
	}
	n.Version = old.Version + 1
	proposed := maps.Clone(p.classifications)
	proposed[n.ID] = n
	if err := validateTree(proposed, func(n Classification) string { return n.ParentID }); err != nil {
		return err
	}
	p.classifications = proposed
	action := "node.updated"
	if !exists {
		action = "node.created"
	}
	p.record(Event{ObjectID: n.ID, Action: action, BeforeParent: old.ParentID, ParentID: n.ParentID, Archived: n.Archived})
	return nil
}

func (p *Project) Ticket(id string) (Ticket, error) {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()

	return p.ticket(id)
}

func (p *Project) ticket(id string) (Ticket, error) {
	t, ok := p.tickets[id]
	if !ok {
		return Ticket{}, ErrNotFound
	}
	t.DependsOn = slices.Clone(t.DependsOn)
	return t, nil
}

// AddTicket creates a todo and consumes a project ticket number only after successful validation.
func (p *Project) AddTicket(input Ticket) (Ticket, error) {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()

	return p.addTicket(input)
}

func (p *Project) addTicket(input Ticket) (Ticket, error) {
	if p.details.Archived {
		return Ticket{}, ErrArchived
	}
	if input.ID == "" || !validName(input.Title) || (input.WorkBranch != "" && !repository.ValidBranch(input.WorkBranch)) {
		return Ticket{}, ErrInvalid
	}
	if _, found := p.tickets[input.ID]; found {
		return Ticket{}, ErrInvalid
	}
	if input.Kind == "" {
		input.Kind = p.details.DefaultKind
	}
	if !validKind(input.Kind) {
		return Ticket{}, ErrInvalid
	}
	node, err := p.ticketPlacement(input.ParentID, input.ClassificationID)
	if err != nil {
		return Ticket{}, err
	}
	if p.ticketHasActive(input.ParentID) {
		return Ticket{}, ErrActiveExecution
	}
	input.ClassificationID = node
	input.Key = fmt.Sprintf("%s-%03d", p.details.Key, p.nextNumber)
	input.State, input.Column, input.Version = Todo, TodoColumn, 1
	input.Archived, input.ClosureValid = false, false
	input.ClosureID = ""
	input.TaskVersion, input.AssignmentEpoch = 1, 0
	input.AssigneeID, input.PrimarySessionID, input.CompletionID = "", "", ""
	if input.CompletionGate == "" {
		input.CompletionGate = WorkCompleted
		if input.Kind == Code {
			input.CompletionGate = Merged
		}
	}
	if input.CompletionGate != WorkCompleted && input.CompletionGate != Merged {
		return Ticket{}, ErrInvalid
	}
	input.Position = p.nextTicketPosition(input, "")
	input.DependsOn = slices.Clone(input.DependsOn)
	proposed := maps.Clone(p.tickets)
	proposed[input.ID] = input
	if err := validateTickets(proposed); err != nil {
		return Ticket{}, err
	}
	p.tickets = proposed
	p.nextNumber++
	p.invalidate("Child added: "+input.ID, input.ParentID)
	p.record(Event{ObjectID: input.ID, Action: "ticket.created", ParentID: input.ParentID, State: Todo})
	return p.ticket(input.ID)
}

func (p *Project) UpdateTicket(id string, expected uint64, title, description, parentID, classificationID string, dependsOn []string, archived bool) error {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()

	if p.details.Archived {
		return ErrArchived
	}
	old, err := p.ticket(id)
	if err != nil {
		return err
	}
	if old.Version != expected {
		return ErrVersion
	}
	if !validName(title) {
		return ErrInvalid
	}
	if old.Archived && (archived || title != old.Title || description != old.Description ||
		parentID != old.ParentID || classificationID != old.ClassificationID || !slices.Equal(dependsOn, old.DependsOn)) {
		return ErrArchived
	}
	if err := p.classificationVisible(old.ClassificationID); err != nil {
		return err
	}
	cancelledSource := false
	for ancestor := old.ParentID; ancestor != ""; ancestor = p.tickets[ancestor].ParentID {
		source := p.tickets[ancestor]
		if source.Archived {
			return ErrArchived
		}
		cancelledSource = cancelledSource || source.State == Cancelled
	}
	if cancelledSource {
		return ErrInvalidScope
	}
	node, err := p.ticketPlacement(parentID, classificationID)
	if err != nil {
		return err
	}
	structural := old.ParentID != parentID || old.ClassificationID != node || old.Archived != archived
	// Structural edits change the scope accepted by the owner. Require an
	// explicit reopen so the previous closure remains attributable.
	if structural && old.ClosureValid {
		return ErrCapability
	}
	if structural && (p.ticketHasActive(parentID) || p.hasActive(func(t Ticket) bool { return p.inTicketTree(t.ID, id) })) {
		return ErrActiveExecution
	}
	definitionChanged := title != old.Title || description != old.Description || !slices.Equal(dependsOn, old.DependsOn)
	if definitionChanged && (old.State == Done || old.State == Cancelled) {
		return ErrCapability
	}
	next := old
	next.Title, next.Description, next.ParentID, next.ClassificationID, next.Archived = title, description, parentID, node, archived
	next.DependsOn = slices.Clone(dependsOn)
	next.Version++
	if definitionChanged || structural {
		next.TaskVersion++
	}
	proposed := maps.Clone(p.tickets)
	proposed[id] = next
	if err := validateTickets(proposed); err != nil {
		return err
	}
	if old.ClassificationID != node {
		for ticketID, child := range proposed {
			if ticketID != id && p.inTicketTree(ticketID, id) {
				child.ClassificationID = node
				child.Version++
				proposed[ticketID] = child
			}
		}
	}
	p.tickets = proposed
	if structural || definitionChanged {
		p.invalidate("Child updated: "+id, old.ParentID, parentID)
	}
	p.record(Event{ObjectID: id, Action: "ticket.updated", BeforeParent: old.ParentID, ParentID: parentID, Archived: archived})
	return nil
}

func (p *Project) ticketPlacement(parentID, node string) (string, error) {
	if parentID != "" {
		parent, ok := p.tickets[parentID]
		if !ok {
			return "", ErrNotFound
		}
		if err := p.ticketVisible(parent); err != nil {
			return "", err
		}
		for ancestor := parentID; ancestor != ""; ancestor = p.tickets[ancestor].ParentID {
			if p.tickets[ancestor].State == Cancelled {
				return "", ErrInvalidScope
			}
		}
		if node != "" && node != parent.ClassificationID {
			return "", ErrInvalidScope
		}
		node = parent.ClassificationID
	}
	return node, p.classificationVisible(node)
}

func (p *Project) classificationVisible(id string) error {
	for id != "" {
		n, ok := p.classifications[id]
		if !ok {
			return ErrNotFound
		}
		if n.Archived {
			return ErrArchived
		}
		id = n.ParentID
	}
	return nil
}

func (p *Project) ticketVisible(t Ticket) error {
	for id := t.ID; id != ""; id = p.tickets[id].ParentID {
		if p.tickets[id].Archived {
			return ErrArchived
		}
	}
	return p.classificationVisible(t.ClassificationID)
}

func (p *Project) inTicketTree(id, root string) bool {
	for id != "" {
		if id == root {
			return true
		}
		id = p.tickets[id].ParentID
	}
	return false
}

func (p *Project) inClassification(id, root string) bool {
	for id != "" {
		if id == root {
			return true
		}
		id = p.classifications[id].ParentID
	}
	return false
}

// An archive must not hide a pending owner decision even when all runs ended.
func (p *Project) hasActiveOrProgress(test func(Ticket) bool) bool {
	for _, t := range p.tickets {
		if (t.Column == ProgressColumn || p.ticketHasActive(t.ID)) && test(t) {
			return true
		}
	}
	return false
}

func (p *Project) hasActive(test func(Ticket) bool) bool {
	// A parent in the progress column has no execution of its own.
	parents := make(map[string]bool)
	for _, t := range p.tickets {
		parents[t.ParentID] = true
	}
	for _, t := range p.tickets {
		if (t.State == InProgress && !parents[t.ID] || p.ticketHasActive(t.ID)) && test(t) {
			return true
		}
	}
	return false
}

func (p *Project) invalidate(reason string, parents ...string) {
	seen := map[string]bool{}
	for _, parent := range parents {
		for parent != "" && !seen[parent] {
			t := p.tickets[parent]
			if t.State == Done {
				p.reopen(&t)
				t.State, t.Column = InProgress, ProgressColumn
				p.saveExecutionTicket(t, "parent.invalidated", reason)
			} else {
				t.Version++
				p.tickets[parent] = t
			}
			seen[parent] = true
			parent = t.ParentID
		}
	}
}

func (p *Project) nextTicketPosition(input Ticket, exclude string) int64 {
	var pos int64
	for id, t := range p.tickets {
		if id != exclude && t.ParentID == input.ParentID &&
			t.ClassificationID == input.ClassificationID && t.State == input.State && t.Column == input.Column {
			pos = max(pos, t.Position)
		}
	}
	return pos + 1024
}

func (p *Project) record(event Event) { p.events = append(p.events, event); p.details.Version++ }

func validName(s string) bool {
	return strings.TrimSpace(s) != "" && len(utf16.Encode([]rune(s))) <= 200
}
func validKind(k Kind) bool { return k == Code || k == General }

func validKey(key string) bool {
	if len(key) < 2 || len(key) > 16 || key[0] < 'A' || key[0] > 'Z' {
		return false
	}
	for _, c := range key {
		if !(c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
			return false
		}
	}
	return true
}
