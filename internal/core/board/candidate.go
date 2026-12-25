package board

import (
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/zxy920319/WuMode-Hub/internal/core/requirements"
)

var reviewKey = regexp.MustCompile("^[a-zA-Z0-9._-]{1,128}$")

type CandidateRef struct {
	ID       string
	Revision uint64
}
type Proposal struct {
	RetroID, Key                string
	RetroRevision               uint64
	Title, Body, FutureUse      string
	Module, ChangeType, Version string
	Evidence, Assumptions       []string
	Suggested, Change           string
	Replaces                    []CandidateRef
}
type Target struct{ Kind, ID string }
type CandidateReview struct {
	Action                            *Improvement
	Decision, Classification, Receipt string
	Target                            Target
}
type Candidate struct {
	Proposal
	ID, ProjectID, SourceSHA256 string
	State, Status, SupersededBy string
	Revision                    uint64
	Author, Editor, Reviewer    Provenance
	Approval                    CandidateReview
	BaselineRevision            uint64
	BaselineSHA256              string
	TicketID                    string
	Proof                       Implementation
	fingerprint                 string
}

func cloneCandidate(c Candidate) Candidate {
	if c.Approval.Action != nil {
		action := cloneImprovement(*c.Approval.Action)
		c.Approval.Action = &action
	}
	c.Evidence = slices.Clone(c.Evidence)
	c.Assumptions = slices.Clone(c.Assumptions)
	c.Replaces = slices.Clone(c.Replaces)
	return c
}

// Revision zero selects the latest candidate. Previous decisions remain readable.
func (p *Project) Candidate(id string, revision uint64) (Candidate, error) {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	history := p.reviews.candidates[id]
	if revision == 0 {
		revision = uint64(len(history))
	}
	if revision == 0 || revision > uint64(len(history)) {
		return Candidate{}, ErrNotFound
	}
	return cloneCandidate(history[revision-1]), nil
}

func (p *Project) matchCandidate(id string, expected uint64) (Candidate, error) {
	history := p.reviews.candidates[id]
	if len(history) == 0 {
		return Candidate{}, ErrNotFound
	}
	if expected != uint64(len(history)) {
		return Candidate{}, ErrVersion
	}
	return history[expected-1], nil
}

func (p *Project) saveCandidate(c Candidate, editor Provenance) Candidate {
	c.Revision++
	c.Editor = editor
	p.reviews.candidates[c.ID] = append(p.reviews.candidates[c.ID], cloneCandidate(c))
	p.record(Event{ObjectID: c.ID, Action: "candidate." + c.State, Reason: c.Status})
	return cloneCandidate(c)
}

func validClass(class string) bool {
	switch class {
	case "project_fact", "recommendation", "execution_rule", "improvement":
		return true
	}
	return false
}

func (in Proposal) valid() bool {
	if !reviewKey.MatchString(in.Key) || !validName(in.Title) || strings.TrimSpace(in.Body) == "" || len(in.Body) > 50000 || !hasText(in.FutureUse) || len(in.FutureUse) > 4000 {
		return false
	}
	for _, s := range []string{in.Module, in.ChangeType, in.Version} {
		if !hasText(s) || len(s) > 500 {
			return false
		}
	}
	if !validClass(in.Suggested) || len(in.Evidence) == 0 || !validNotes(in.Evidence, 30) || !validNotes(in.Assumptions, 30) {
		return false
	}
	switch in.Change {
	case "add":
		return len(in.Replaces) == 0
	case "revise", "merge", "simplify", "retire":
		return len(in.Replaces) > 0 && len(in.Replaces) <= 10
	}
	return false
}

func (p *Project) replacements(refs []CandidateRef) ([]Candidate, error) {
	seen := map[string]bool{}
	var prior []Candidate
	for _, ref := range refs {
		old, err := p.matchCandidate(ref.ID, ref.Revision)
		if err != nil {
			return nil, err
		}
		if seen[old.ID] || old.State == "retired" || old.State == "rejected" {
			return nil, ErrInvalid
		}
		seen[old.ID] = true
		prior = append(prior, old)
	}
	return prior, nil
}

func (p *Project) Propose(actor Actor, id string, in Proposal, at time.Time) (Candidate, error) {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	author, err := p.reviewer(actor, false, at)
	if err != nil {
		return Candidate{}, err
	}
	if !hasText(id) || !in.valid() {
		return Candidate{}, ErrInvalid
	}
	history := p.reviews.reports[in.RetroID]
	if in.RetroRevision == 0 || in.RetroRevision > uint64(len(history)) {
		return Candidate{}, ErrNotFound
	}
	source := history[in.RetroRevision-1]
	if strings.TrimSpace(source.Body) == "" {
		return Candidate{}, ErrInvalid
	}
	meaning := in
	meaning.Key = ""
	if len(meaning.Assumptions) == 0 {
		meaning.Assumptions = nil
	}
	if len(meaning.Replaces) == 0 {
		meaning.Replaces = nil
	}
	fingerprint, err := reviewDigest(meaning)
	if err != nil {
		return Candidate{}, err
	}
	duplicate := false
	for _, versions := range p.reviews.candidates {
		c := versions[len(versions)-1]
		if c.RetroID == in.RetroID && c.Key == in.Key {
			if c.fingerprint != fingerprint {
				return Candidate{}, ErrProposalKey
			}
			return cloneCandidate(c), nil
		}
		if c.fingerprint == fingerprint && c.State != "rejected" && c.State != "retired" {
			duplicate = true
		}
	}
	if duplicate {
		return Candidate{}, ErrDuplicateCandidate
	}
	if len(p.reviews.candidates[id]) != 0 {
		return Candidate{}, ErrVersion
	}
	if len(p.reviews.candidates) >= 10000 {
		return Candidate{}, ErrInvalid
	}
	if _, err := p.replacements(in.Replaces); err != nil {
		return Candidate{}, err
	}
	c := Candidate{Proposal: in, ID: id, ProjectID: p.details.ID, SourceSHA256: source.SHA256, Author: author, State: "proposed", Status: "not_approved", fingerprint: fingerprint}
	return p.saveCandidate(c, author), nil
}

// Originals is supplied by the server, separately from review and proof data.
// Callers serialize requirements publication with these board operations.
type Originals struct {
	Documents          *requirements.Project
	RepositoryID       string
	RepositoryRevision uint64
}

func (p *Project) publication(originals Originals, target Target) (requirements.Revision, error) {
	if !hasText(target.ID) {
		return requirements.Revision{}, ErrInvalid
	}
	if target.Kind == "repository" {
		if target.ID != originals.RepositoryID || originals.RepositoryRevision == 0 {
			return requirements.Revision{}, ErrNotFound
		}
		return requirements.Revision{Number: originals.RepositoryRevision}, nil
	}
	docs := originals.Documents
	if docs == nil || docs.InstructionsID() != p.details.ID {
		return requirements.Revision{}, ErrNotFound
	}
	doc, err := docs.Document(target.ID)
	if err != nil || string(doc.Kind) != target.Kind {
		return requirements.Revision{}, ErrNotFound
	}
	if doc.Archived {
		return requirements.Revision{}, ErrArchived
	}
	if doc.Published == 0 {
		return requirements.Revision{}, nil
	}
	return docs.Current(target.ID)
}

func (p *Project) ReviewCandidate(actor Actor, id string, expected uint64, in CandidateReview, originals Originals, at time.Time) (Candidate, error) {
	p.work.mu.Lock()
	defer p.work.mu.Unlock()
	reviewer, err := p.reviewer(actor, true, at)
	if err != nil {
		return Candidate{}, err
	}
	c, err := p.matchCandidate(id, expected)
	if err != nil {
		return Candidate{}, err
	}
	if c.State != "proposed" || !hasText(in.Receipt) || len(in.Receipt) > 4000 {
		return Candidate{}, ErrInvalid
	}
	if in.Action != nil && (in.Decision != "approve" || in.Classification != "improvement") {
		return Candidate{}, ErrInvalid
	}
	switch in.Decision {
	case "reject":
		if in.Classification != "" || in.Target != (Target{}) {
			return Candidate{}, ErrInvalid
		}
		c.State = "rejected"
	case "approve":
		if !validClass(in.Classification) {
			return Candidate{}, ErrInvalid
		}
		prior, err := p.replacements(c.Replaces)
		if err != nil {
			return Candidate{}, err
		}
		if in.Classification == "improvement" {
			if in.Action == nil || !in.Action.valid() || in.Action.RetroID != c.RetroID || in.Action.CandidateID != c.ID || in.Target != (Target{}) || c.Change != "add" {
				return Candidate{}, ErrInvalid
			}
			action := *in.Action
			action.ClassificationID, err = p.improvementPlacement(action)
			if err != nil {
				return Candidate{}, err
			}
			in.Action = &action
		} else {
			if in.Classification == "execution_rule" && in.Target.Kind != "instruction" || in.Target.Kind == "repository" && len(prior) > 0 {
				return Candidate{}, ErrInvalid
			}
			for _, old := range prior {
				if old.Approval.Classification == "improvement" || old.Approval.Target != (Target{}) && old.Approval.Target != in.Target {
					return Candidate{}, ErrInvalid
				}
			}
			baseline, err := p.publication(originals, in.Target)
			if err != nil {
				return Candidate{}, err
			}
			c.BaselineRevision, c.BaselineSHA256 = baseline.Number, baseline.SHA256
		}
		c.State, c.Status = "approved", "pending"
	default:
		return Candidate{}, ErrInvalid
	}
	c.Approval, c.Reviewer = in, reviewer
	return p.saveCandidate(c, reviewer), nil
}
