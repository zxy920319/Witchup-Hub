package board

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/zxy920319/WuMode-Hub/internal/core/requirements"
)

var (
	ErrRetroOpen          = errors.New("RETROSPECTIVE_OPEN")
	ErrRecorded           = errors.New("RETROSPECTIVE_RECORDED")
	ErrNotApproved        = errors.New("CANDIDATE_NOT_APPROVED")
	ErrNotImplemented     = errors.New("ACTION_NOT_IMPLEMENTED")
	ErrDuplicateCandidate = errors.New("CANDIDATE_DUPLICATE")
	ErrProposalKey        = errors.New("PROPOSAL_KEY_REUSED")
	ErrActionKey          = errors.New("ACTION_KEY_REUSED")
	ErrChangedKey         = errors.New("ACTION_KEY_CHANGED")
)

// The project mutex protects all revisions and the ticket/link transaction.
type reviewLog struct {
	reports    map[string][]Retrospective
	candidates map[string][]Candidate
	links      map[string][]string
	actions    map[string]ImprovementLink
}

func newReviewLog() reviewLog {
	return reviewLog{
		reports:    make(map[string][]Retrospective),
		candidates: make(map[string][]Candidate),
		links:      make(map[string][]string),
		actions:    make(map[string]ImprovementLink),
	}
}

// An empty scope is the project board. A non-empty scope selects one subtree.
type RetroScope struct{ TicketID, ClassificationID string }
type RetroDraft struct {
	Title, Body, Receipt string
	SourceIDs, Unknowns  []string
}
type Source struct {
	ID, Kind string
	Version  uint64
}
type Provenance struct {
	ActorID, SessionID, Source string
	At                         time.Time
}
type RetroStart struct {
	ID, Instruction, AuthorizationDecisionID string
	Scope                                    RetroScope
	Draft                                    RetroDraft
}

type Retrospective struct {
	AuthorizationDecisionID string
	RetroDraft
	ID, ProjectID, Instruction, State, SHA256 string
	Scope                                     RetroScope
	Sources                                   []Source
	Revision                                  uint64
	Author, Editor                            Provenance
}

// Authorize the project and read/plan grants before entering the aggregate,
// just as for execution commands. Only an authenticated owner may decide.
func (p *Project) reviewer(actor Actor, ownerOnly bool, at time.Time) (Provenance, error) {
	if p.details.Archived {
		return Provenance{}, ErrArchived
	}
	if at.IsZero() {
		return Provenance{}, ErrInvalid
	}
	if hasText(actor.OwnerID) && actor.SessionID == "" {
		return Provenance{ActorID: actor.OwnerID, Source: "owner_confirmed", At: at.UTC()}, nil
	}
	if !ownerOnly && actor.OwnerID == "" && actor.SessionID != "" {
		if session, err := p.activeSession(actor.SessionID); err == nil {
			return Provenance{ActorID: session.ActorID, SessionID: session.ID, Source: "session_reported", At: at.UTC()}, nil
		}
	}
	return Provenance{}, ErrForbidden
}

func (p *Project) checkRetroScope(s RetroScope) error {
	if s.TicketID != "" {
		if s.ClassificationID != "" {
			return ErrInvalidScope
		}
		t, err := p.ticket(s.TicketID)
		if err != nil {
			return err
		}
		return p.ticketVisible(t)
	}
	return p.classificationVisible(s.ClassificationID)
}

func (p *Project) within(s RetroScope, ticketID string) bool {
	t, ok := p.tickets[ticketID]
	if !ok {
		return false
	}
	if s.TicketID != "" {
		return p.inTicketTree(ticketID, s.TicketID)
	}
	return s.ClassificationID == "" || p.inClassification(t.ClassificationID, s.ClassificationID)
}

func (p *Project) resolveSource(s RetroScope, id string, docs *requirements.Project) (Source, error) {
	var ticketID string
	src := Source{ID: id, Version: 1}
	switch {
	case p.tickets[id].ID != "":
		ticketID, src.Kind, src.Version = id, "ticket", p.tickets[id].Version
	case p.work.executions[id].Binding.ID != "":
		run := p.work.executions[id]
		ticketID, src.Kind, src.Version = run.Binding.TicketID, "execution", run.Version
	case p.work.completions[id].ID != "":
		ticketID, src.Kind = p.work.completions[id].TicketID, "completion"
	case p.work.closures[id].ID != "":
		ticketID, src.Kind = p.work.closures[id].TicketID, "closure"
	default:
		if docs == nil || docs.InstructionsID() != p.details.ID {
			return Source{}, ErrNotFound
		}
		if ref, err := docs.Reference(id); err == nil {
			if s == (RetroScope{}) || slices.ContainsFunc(ref.TicketIDs, func(key string) bool { return p.within(s, key) }) {
				return Source{ID: id, Kind: "reference", Version: ref.Version}, nil
			}
			return Source{}, ErrNotFound
		}
		if decision, ok := p.scopedDecision(s, id, docs); ok {
			return Source{ID: id, Kind: "decision", Version: decision.Version}, nil
		}
		return Source{}, ErrNotFound
	}
	if !p.within(s, ticketID) {
		return Source{}, ErrNotFound
	}
	return src, nil
}

func copyRetro(r Retrospective) Retrospective {
	r.SourceIDs = slices.Clone(r.SourceIDs)
	r.Sources = slices.Clone(r.Sources)
	r.Unknowns = slices.Clone(r.Unknowns)
	return r
}

func (p *Project) CreateRetrospective(actor Actor, start RetroStart, originals Originals, at time.Time) (Retrospective, error) {
	id, scope, instruction, draft := start.ID, start.Scope, start.Instruction, start.Draft
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	author, err := p.reviewer(actor, false, at)
	if err != nil {
		return Retrospective{}, err
	}
	if !hasText(id) || !hasText(instruction) || len(instruction) > 4000 || draft.Receipt != "" {
		return Retrospective{}, ErrInvalid
	}
	if len(p.reviews.reports[id]) != 0 {
		return Retrospective{}, ErrVersion
	}
	for _, history := range p.reviews.reports {
		last := history[len(history)-1]
		if last.Scope == scope && last.State == "draft" {
			return Retrospective{}, ErrRetroOpen
		}
	}
	r := Retrospective{ID: id, ProjectID: p.details.ID, Instruction: instruction, Scope: scope, State: "draft", Author: author, Editor: author}
	if start.AuthorizationDecisionID != "" {
		decision, ok := p.scopedDecision(scope, start.AuthorizationDecisionID, originals.Documents)
		if !ok {
			return Retrospective{}, ErrNotFound
		}
		if !decision.OwnerAuthored || (actor.OwnerID != "" && decision.ActorID != actor.OwnerID) {
			return Retrospective{}, ErrForbidden
		}
		r.AuthorizationDecisionID = decision.ID
	}
	return p.writeRetro(r, draft, false, originals.Documents)
}

func (p *Project) SaveRetrospective(actor Actor, id string, expected uint64, draft RetroDraft, record bool, docs *requirements.Project, at time.Time) (Retrospective, error) {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	editor, err := p.reviewer(actor, false, at)
	if err != nil {
		return Retrospective{}, err
	}
	history := p.reviews.reports[id]
	if len(history) == 0 {
		return Retrospective{}, ErrNotFound
	}
	r := history[len(history)-1]
	if r.Revision != expected {
		return Retrospective{}, ErrVersion
	}
	if r.State != "draft" {
		return Retrospective{}, ErrRecorded
	}
	r.Editor = editor
	return p.writeRetro(r, draft, record, docs)
}

func (p *Project) writeRetro(r Retrospective, draft RetroDraft, record bool, docs *requirements.Project) (Retrospective, error) {
	if err := p.checkRetroScope(r.Scope); err != nil {
		return Retrospective{}, err
	}
	if !validName(draft.Title) || len(draft.Body) > 200000 || len(draft.Receipt) > 4000 || len(draft.SourceIDs) > 100 || !validNotes(draft.Unknowns, 50) {
		return Retrospective{}, ErrInvalid
	}
	if record {
		if strings.TrimSpace(draft.Body) == "" && strings.TrimSpace(draft.Receipt) == "" {
			return Retrospective{}, ErrInvalid
		}
		r.State = "recorded"
	}
	// A text-only revision preserves the versions originally inspected.
	if draft.SourceIDs == nil {
		draft.SourceIDs = r.SourceIDs
	} else {
		r.Sources = nil
		seen := map[string]bool{}
		for _, id := range draft.SourceIDs {
			if !hasText(id) || seen[id] {
				return Retrospective{}, ErrInvalid
			}
			seen[id] = true
			src, err := p.resolveSource(r.Scope, id, docs)
			if err != nil {
				return Retrospective{}, err
			}
			r.Sources = append(r.Sources, src)
		}
	}
	r.RetroDraft = draft
	r.Revision++
	r.SHA256 = ""
	hash, err := reviewDigest(r)
	if err != nil {
		return Retrospective{}, err
	}
	r.SHA256 = hash
	p.reviews.reports[r.ID] = append(p.reviews.reports[r.ID], copyRetro(r))
	p.record(Event{ObjectID: r.ID, Action: "retrospective." + r.State})
	return copyRetro(r), nil
}

func validNotes(values []string, limit int) bool {
	if len(values) > limit {
		return false
	}
	seen := map[string]bool{}
	for _, v := range values {
		if !hasText(v) || len(v) > 2000 || seen[v] {
			return false
		}
		seen[v] = true
	}
	return true
}

func reviewDigest(value any) (string, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return "", ErrInvalid
	}
	return fmt.Sprintf("%x", sha256.Sum256(data)), nil
}

// Revision zero selects the latest revision. Action links are read separately.
func (p *Project) Retrospective(id string, revision uint64) (Retrospective, error) {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	history := p.reviews.reports[id]
	if revision == 0 {
		revision = uint64(len(history))
	}
	if revision == 0 || revision > uint64(len(history)) {
		return Retrospective{}, ErrNotFound
	}
	return copyRetro(history[revision-1]), nil
}

func (p *Project) scopedDecision(scope RetroScope, id string, docs *requirements.Project) (requirements.Decision, bool) {
	if docs != nil && docs.InstructionsID() == p.details.ID {
		for key := range p.tickets {
			if !p.within(scope, key) {
				continue
			}
			for _, decision := range docs.Decisions(key) {
				if decision.ID == id {
					return decision, true
				}
			}
		}
	}
	return requirements.Decision{}, false
}
