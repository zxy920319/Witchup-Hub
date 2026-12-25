package board

import (
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/zxy920319/WuMode-Hub/internal/core/executioncontext"
	"github.com/zxy920319/WuMode-Hub/internal/core/requirements"
)

type Improvement struct {
	RetroID, CandidateID, Key         string
	ParentID, ClassificationID, Title string
	Kind                              Kind
	Definition                        executioncontext.Definition
	Priority                          string
	Tags                              []string
	CompletionGate                    CompletionGate
}
type ImprovementLink struct {
	Improvement
	ProjectID, TicketID string
	CandidateRevision   uint64
	CreatedBy           Provenance
	fingerprint         string
}

func cloneLink(link ImprovementLink) ImprovementLink {
	link.Improvement = cloneImprovement(link.Improvement)
	return link
}

func cloneImprovement(link Improvement) Improvement {
	link.Tags = slices.Clone(link.Tags)
	d := &link.Definition
	d.Scope = slices.Clone(d.Scope)
	d.OutOfScope = slices.Clone(d.OutOfScope)
	d.Acceptance = slices.Clone(d.Acceptance)
	d.SpecIDs = slices.Clone(d.SpecIDs)
	d.DependsOnIDs = slices.Clone(d.DependsOnIDs)
	d.ResourceScopes = slices.Clone(d.ResourceScopes)
	return link
}

// Improvement returns an independent snapshot of the action for a ticket.
func (p *Project) Improvement(ticketID string) (ImprovementLink, bool) {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	link, ok := p.reviews.actions[ticketID]
	return cloneLink(link), ok
}

func (p *Project) Improvements(retroID string) ([]ImprovementLink, error) {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	if len(p.reviews.reports[retroID]) == 0 {
		return nil, ErrNotFound
	}
	ids := p.reviews.links[retroID]
	links := make([]ImprovementLink, 0, len(ids))
	for _, id := range ids {
		links = append(links, cloneLink(p.reviews.actions[id]))
	}
	return links, nil
}

func (in Improvement) valid() bool {
	if !reviewKey.MatchString(in.Key) || !validName(in.Title) || !validKind(in.Kind) || !validNotes(in.Tags, 20) {
		return false
	}
	switch in.Priority {
	case "", "P0", "P1", "P2", "P3":
	default:
		return false
	}
	for _, tag := range in.Tags {
		if len(tag) > 50 {
			return false
		}
	}
	d := in.Definition
	if strings.TrimSpace(d.Description) == "" || len(d.Description) > 200000 || len(d.Acceptance) == 0 || len(d.Acceptance) > 4096 {
		return false
	}
	for _, list := range [][]string{d.Scope, d.OutOfScope, d.DependsOnIDs, d.SpecIDs, d.ResourceScopes} {
		if !validNotes(list, 100) {
			return false
		}
	}
	seen := map[string]bool{}
	for _, ac := range d.Acceptance {
		if !hasText(ac.ID) || !hasText(ac.Text) || seen[ac.ID] || (ac.Verification != "" && ac.Verification != "human" && ac.Verification != "agent") {
			return false
		}
		seen[ac.ID] = true
	}
	return true
}

func (p *Project) improvementPlacement(in Improvement) (string, error) {
	scope := p.reviews.reports[in.RetroID][0].Scope
	if err := p.checkRetroScope(scope); err != nil {
		return "", err
	}
	node, err := p.ticketPlacement(in.ParentID, in.ClassificationID)
	if err != nil {
		return "", err
	}
	if scope.TicketID != "" && !p.within(scope, in.ParentID) || scope.ClassificationID != "" && !p.inClassification(node, scope.ClassificationID) {
		return "", ErrInvalidScope
	}
	return node, nil
}

// CreateImprovement uses the ordinary ticket validator. No writes occur until
// the proposal, idempotency key and placement all pass under the project lock.
func (p *Project) CreateImprovement(actor Actor, ticketID string, expected uint64, in Improvement, at time.Time) (Ticket, error) {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	author, err := p.reviewer(actor, false, at)
	if err != nil {
		return Ticket{}, err
	}
	reports := p.reviews.reports[in.RetroID]
	versions := p.reviews.candidates[in.CandidateID]
	if len(reports) == 0 || len(versions) == 0 || versions[0].RetroID != in.RetroID {
		return Ticket{}, ErrNotFound
	}
	if !in.valid() {
		return Ticket{}, ErrInvalid
	}
	meaning := in
	meaning.Key = ""
	hash, err := reviewDigest(meaning)
	if err != nil {
		return Ticket{}, err
	}
	for _, linkedID := range p.reviews.links[in.RetroID] {
		link := p.reviews.actions[linkedID]
		if link.CandidateID != in.CandidateID && link.Key != in.Key {
			continue
		}
		if link.fingerprint != hash {
			return Ticket{}, ErrActionKey
		}
		if link.Key != in.Key {
			return Ticket{}, ErrChangedKey
		}
		return p.ticket(link.TicketID)
	}
	c, err := p.matchCandidate(in.CandidateID, expected)
	if err != nil {
		return Ticket{}, err
	}
	if c.State != "approved" || c.Approval.Classification != "improvement" || c.Status != "pending" {
		return Ticket{}, ErrNotApproved
	}
	node, err := p.improvementPlacement(in)
	if err != nil {
		return Ticket{}, err
	}
	in.ClassificationID = node
	if c.Approval.Action == nil || !reflect.DeepEqual(in, *c.Approval.Action) {
		return Ticket{}, ErrInvalid
	}
	ticket, err := p.addTicket(Ticket{
		ID: ticketID, ParentID: in.ParentID, ClassificationID: node, Title: in.Title, Kind: in.Kind,
		Description: in.Definition.Description, DependsOn: in.Definition.DependsOnIDs, CompletionGate: in.CompletionGate,
	})
	if err != nil {
		return Ticket{}, err
	}
	link := ImprovementLink{Improvement: in, TicketID: ticket.ID, ProjectID: p.details.ID, CandidateRevision: c.Revision, CreatedBy: author, fingerprint: hash}
	link.ClassificationID = ticket.ClassificationID
	p.reviews.actions[ticket.ID] = cloneLink(link)
	p.reviews.links[in.RetroID] = append(p.reviews.links[in.RetroID], ticket.ID)
	c.Status, c.TicketID = "ticket_created", ticket.ID
	p.saveCandidate(c, author)
	return ticket, nil
}

type Implementation struct {
	Kind, Receipt                     string
	TicketID, CompletionID, ClosureID string
	Revision                          uint64
	SHA256, Excerpt                   string
	Commit, Path, Evidence            string
}

// Clear the selected kind’s fields on this value copy. Any remaining payload
// belongs to a different proof kind. ApplyCandidate checks the original evidence.
func (in Implementation) valid() bool {
	if !hasText(in.Receipt) || len(in.Receipt) > 4000 {
		return false
	}
	switch in.Kind {
	case "completion":
		in.TicketID, in.CompletionID, in.ClosureID = "", "", ""
	case "publication":
		in.Revision, in.SHA256, in.Excerpt = 0, "", ""
	case "repository_report":
		in.Commit, in.Path, in.Evidence = "", "", ""
	default:
		return false
	}
	return in == (Implementation{Kind: in.Kind, Receipt: in.Receipt})
}

func (p *Project) verifyImprovement(c Candidate, in Implementation) error {
	if c.Approval.Classification != "improvement" || c.Status != "ticket_created" || in.TicketID != c.TicketID {
		return ErrNotImplemented
	}
	t, ok := p.tickets[c.TicketID]
	if !ok || t.State != Done || t.Archived {
		return ErrNotImplemented
	}
	if (in.CompletionID == "") == (in.ClosureID == "") || t.CompletionID != in.CompletionID || t.ClosureID != in.ClosureID || in.ClosureID != "" && !t.ClosureValid {
		return ErrNotImplemented
	}
	return nil
}

func verifyPublication(c Candidate, in Implementation, current requirements.Revision, prior []Candidate) error {
	if current.Number <= c.BaselineRevision || current.Number != in.Revision || current.SHA256 != in.SHA256 {
		return ErrNotImplemented
	}
	if c.Change == "retire" {
		if in.Excerpt != "" {
			return ErrInvalid
		}
	} else if strings.TrimSpace(in.Excerpt) == "" || len(in.Excerpt) > 50000 || !strings.Contains(current.Body, in.Excerpt) {
		return ErrNotImplemented
	}
	for _, old := range prior {
		if old.Proof.Excerpt != "" && strings.Contains(current.Body, old.Proof.Excerpt) {
			return ErrNotImplemented
		}
	}
	return nil
}

// ApplyCandidate records owner proof without modifying the original document
// or marking a repository report as verified.
func (p *Project) ApplyCandidate(actor Actor, id string, expected uint64, in Implementation, originals Originals, at time.Time) (Candidate, error) {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	owner, err := p.reviewer(actor, true, at)
	if err != nil {
		return Candidate{}, err
	}
	c, err := p.matchCandidate(id, expected)
	if err != nil {
		return Candidate{}, err
	}
	if c.State != "approved" {
		return Candidate{}, ErrNotApproved
	}
	if !in.valid() {
		return Candidate{}, ErrInvalid
	}
	if in.Kind == "completion" {
		if err := p.verifyImprovement(c, in); err != nil {
			return Candidate{}, err
		}
		c.State, c.Status = "implemented", "applied_to_completion"
	} else {
		target := c.Approval.Target
		if target.Kind == "" {
			return Candidate{}, ErrNotImplemented
		}
		current, err := p.publication(originals, target)
		if err != nil {
			return Candidate{}, err
		}
		prior, err := p.replacements(c.Replaces)
		if err != nil {
			return Candidate{}, err
		}
		switch in.Kind {
		case "repository_report":
			if target.Kind != "repository" || !executioncontext.ValidObjectID(in.Commit) || !hasText(in.Path) || !hasText(in.Evidence) || len(in.Evidence) > 4000 {
				return Candidate{}, ErrInvalid
			}
			c.Status = "pending_external_verification"
		case "publication":
			if target.Kind == "repository" {
				return Candidate{}, ErrInvalid
			}
			if err := verifyPublication(c, in, current, prior); err != nil {
				return Candidate{}, err
			}
			c.State, c.Status = "implemented", "applied_to_revision"
			if c.Change == "retire" {
				c.Status = "retired_original"
			}
			for _, old := range prior {
				old.State, old.SupersededBy = "retired", c.ID
				p.saveCandidate(old, owner)
			}
		default:
			return Candidate{}, ErrInvalid
		}
	}
	c.Proof = in
	return p.saveCandidate(c, owner), nil
}
