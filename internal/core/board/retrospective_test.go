package board

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/zxy920319/WuMode-Hub/internal/core/executioncontext"
	"github.com/zxy920319/WuMode-Hub/internal/core/requirements"
)

func proposalFor(r Retrospective) Proposal {
	return Proposal{RetroID: r.ID, RetroRevision: r.Revision, Key: "proposal", Title: "Fix recurrence", Body: "Check the affected case", FutureUse: "Avoid recurrence", Module: "API", ChangeType: "fix", Version: "v2", Evidence: []string{"Observed twice"}, Suggested: "recommendation", Change: "add"}
}

func TestRetrospectiveApprovalFixture(t *testing.T) {
	var x struct {
		Title, Instruction, Body, ProposalKey, ActionKey, ActionTitle, Classification string
		Steps                                                                         []string
	}
	data, err := os.ReadFile("../../../api/compat/retrospective.json")
	requireOK(t, err)
	requireOK(t, json.Unmarshal(data, &x))
	p := workProject(t, General)
	task, err := p.AddTicket(Ticket{ID: "source", Title: "Original work"})
	requireOK(t, err)
	agent, owner := Actor{SessionID: "one"}, Actor{OwnerID: "owner"}
	draft := RetroDraft{Title: x.Title, Body: x.Body, SourceIDs: []string{task.ID}}
	r, err := p.CreateRetrospective(agent, RetroStart{ID: "retro", Scope: RetroScope{TicketID: task.ID}, Instruction: x.Instruction, Draft: draft}, Originals{}, testTime)
	requireOK(t, err)
	r, err = p.SaveRetrospective(agent, r.ID, r.Revision, draft, true, nil, testTime)
	requireOK(t, err)
	if r.Sources[0].ID != task.ID || r.Author.SessionID != "one" || r.Revision != 2 {
		t.Fatal(r)
	}
	proposal := proposalFor(r)
	proposal.Key = x.ProposalKey
	c, err := p.Propose(agent, "candidate", proposal, testTime)
	requireOK(t, err)
	if c.State != x.Steps[0] || c.RetroRevision != r.Revision || c.RetroID != r.ID || c.SourceSHA256 != r.SHA256 {
		t.Fatal(c)
	}
	review := CandidateReview{Decision: "approve", Classification: x.Classification, Receipt: "confirmed"}
	if _, err = p.ReviewCandidate(agent, c.ID, c.Revision, review, Originals{}, testTime); !errors.Is(err, ErrForbidden) {
		t.Fatal(err)
	}
	action := Improvement{RetroID: r.ID, CandidateID: c.ID, Key: x.ActionKey, ParentID: task.ID, Title: x.ActionTitle, Kind: General, Definition: executioncontext.Definition{Description: "Check recurrence", Scope: []string{"recurrence"}, Acceptance: []executioncontext.Criterion{{ID: "AC-1", Text: "Reproduce twice without duplicates", Required: true}}}}
	if _, err = p.CreateImprovement(agent, "next", c.Revision, action, testTime); !errors.Is(err, ErrNotApproved) {
		t.Fatal(err)
	}
	if _, err := p.ReviewCandidate(owner, c.ID, c.Revision, review, Originals{}, testTime); !errors.Is(err, ErrInvalid) {
		t.Fatalf("approval without action: %v", err)
	}
	approved := cloneImprovement(action)
	review.Action = &approved
	c, err = p.ReviewCandidate(owner, c.ID, c.Revision, review, Originals{}, testTime)
	requireOK(t, err)
	if c.State != x.Steps[1] || c.Approval.Classification != x.Classification || c.Status != "pending" {
		t.Fatal(c)
	}
	approved.Definition.Acceptance[0].Text = "weaker"
	c.Approval.Action.Definition.Acceptance[0].Text = "weaker"
	if _, err := p.CreateImprovement(agent, "next", c.Revision, approved, testTime); !errors.Is(err, ErrInvalid) {
		t.Fatalf("weakened approval: %v", err)
	}
	wrong := action
	wrong.ParentID = ""
	if _, err = p.CreateImprovement(agent, "next", c.Revision, wrong, testTime); !errors.Is(err, ErrInvalidScope) {
		t.Fatal(err)
	}
	ticket, err := p.CreateImprovement(agent, "next", c.Revision, action, testTime)
	requireOK(t, err)
	replay, err := p.CreateImprovement(agent, "retry", c.Revision, action, testTime)
	requireOK(t, err)
	if ticket.ID != replay.ID || ticket.ParentID != task.ID || ticket.State != Todo || ticket.AssigneeID != "" || ticket.Key != "EXEC-002" {
		t.Fatal(ticket, replay)
	}
	different := action
	different.Title = "Another change"
	if _, err := p.CreateImprovement(agent, "retry", c.Revision, different, testTime); !errors.Is(err, ErrActionKey) {
		t.Fatal(err)
	}
	different = action
	different.Key = "other"
	if _, err := p.CreateImprovement(agent, "retry", c.Revision, different, testTime); !errors.Is(err, ErrChangedKey) {
		t.Fatal(err)
	}
	links, err := p.Improvements(r.ID)
	requireOK(t, err)
	if len(links) != 1 || links[0].CandidateRevision != c.Revision || links[0].TicketID != ticket.ID || links[0].CandidateID != c.ID {
		t.Fatal(links)
	}
	links[0].Definition.Acceptance[0].Text = "mutated"
	links, err = p.Improvements(r.ID)
	requireOK(t, err)
	if links[0].Definition.Acceptance[0].Text != "Reproduce twice without duplicates" {
		t.Fatal("mutable action")
	}
	c, err = p.Candidate(c.ID, 0)
	requireOK(t, err)
	if c.Status != x.Steps[2] || c.State != "approved" {
		t.Fatal(c)
	}
	proof := Implementation{Kind: "completion", TicketID: ticket.ID, CompletionID: "wrong", Receipt: "checked"}
	if _, err = p.ApplyCandidate(owner, c.ID, c.Revision, proof, Originals{}, testTime); !errors.Is(err, ErrNotImplemented) {
		t.Fatal(err)
	}
	link, ok := p.Improvement(ticket.ID)
	if !ok || link.TicketID != ticket.ID {
		t.Fatal(link)
	}
	link.Definition.Scope[0] = "mutated"
	link, ok = p.Improvement(ticket.ID)
	if !ok || link.Definition.Scope[0] != "recurrence" {
		t.Fatal(link)
	}
	ctx := currentWork(ticket, "rules")
	ctx.Ticket.Definition = link.Definition
	ctx.Ancestors = []executioncontext.Ancestor{{TicketID: task.ID, TaskVersion: task.TaskVersion}}
	weaker := ctx
	weaker.Ticket.Definition.Acceptance = nil
	if _, err := p.CaptureContext(weaker, testTime); !errors.Is(err, executioncontext.ErrStale) {
		t.Fatalf("dropped acceptance: %v", err)
	}
	run, ctx := startWork(t, p, ticket, ctx, "two")
	done, err := p.Complete(runMatch(t, p, run), Actor{SessionID: "two"}, submissionFor(run), ctx, nil)
	requireOK(t, err)
	if _, err = p.ApplyCandidate(owner, c.ID, c.Revision, proof, Originals{}, done.SubmittedAt); !errors.Is(err, ErrNotImplemented) {
		t.Fatal(err)
	}
	proof.CompletionID = done.ID
	mixed := proof
	mixed.Excerpt = "unrelated publication"
	if _, err := p.ApplyCandidate(owner, c.ID, c.Revision, mixed, Originals{}, done.SubmittedAt); !errors.Is(err, ErrInvalid) {
		t.Fatalf("mixed proof: %v", err)
	}
	c, err = p.ApplyCandidate(owner, c.ID, c.Revision, proof, Originals{}, done.SubmittedAt)
	requireOK(t, err)
	if c.State != "implemented" || c.Status != x.Steps[3] || c.Proof.CompletionID != done.ID {
		t.Fatal(c)
	}
	prior, err := p.Candidate(c.ID, 1)
	requireOK(t, err)
	if prior.State != "proposed" || prior.Proof.Receipt != "" {
		t.Fatal(prior)
	}
}

func TestZeroOutputAndScope(t *testing.T) {
	p := workProject(t, General)
	actor := Actor{SessionID: "one"}
	root, err := p.AddTicket(Ticket{ID: "root", Title: "Root"})
	requireOK(t, err)
	_, err = p.AddTicket(Ticket{ID: "outside", Title: "Unrelated"})
	requireOK(t, err)
	scope := RetroScope{TicketID: root.ID}
	draft := RetroDraft{Title: "Review", SourceIDs: []string{"outside"}}
	create := func(id string) (Retrospective, error) {
		return p.CreateRetrospective(actor, RetroStart{ID: id, Scope: scope, Instruction: "Review this", Draft: draft}, Originals{}, testTime)
	}
	if _, err := create("a"); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	draft.SourceIDs = []string{root.ID}
	r, err := create("a")
	requireOK(t, err)
	if _, err := create("b"); !errors.Is(err, ErrRetroOpen) {
		t.Fatal(err)
	}
	if _, err := p.SaveRetrospective(actor, r.ID, 1, draft, true, nil, testTime); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	draft.Receipt = "No action needed"
	recorded, err := p.SaveRetrospective(actor, r.ID, 1, draft, true, nil, testTime)
	requireOK(t, err)
	if _, err := p.Propose(actor, "receipt-only", proposalFor(recorded), testTime); !errors.Is(err, ErrInvalid) {
		t.Fatalf("receipt-only proposal: %v", err)
	}
	if _, err := p.SaveRetrospective(actor, r.ID, 1, draft, true, nil, testTime); !errors.Is(err, ErrVersion) {
		t.Fatal(err)
	}
	draft.Receipt = ""
	_, err = create("b")
	requireOK(t, err)
	requireOK(t, p.EndSession(actor, "one", testTime.Add(time.Minute)))
	if _, err := p.Propose(actor, "bad", proposalFor(r), testTime); !errors.Is(err, ErrForbidden) {
		t.Fatal(err)
	}
}

func TestSourceVersionsAndProposalIdentity(t *testing.T) {
	p := workProject(t, General)
	requireOK(t, p.SaveClassification(Classification{ID: "scope", Title: "Scope"}, 0))
	task, err := p.AddTicket(Ticket{ID: "task", Title: "Task", ClassificationID: "scope"})
	requireOK(t, err)
	run, current := startWork(t, p, task, currentWork(task, "rules"), "one")
	done, err := p.Complete(runMatch(t, p, run), Actor{SessionID: "one"}, submissionFor(run), current, nil)
	requireOK(t, err)
	docs := requirements.NewProject("project", "", func(id string) bool { return id == task.ID })
	_, err = docs.RecordDecision("ordinary", task.ID, "owner", "Review", testTime)
	requireOK(t, err)
	_, err = docs.RecordOwnerDecision("decision", task.ID, "owner", "Review", testTime)
	requireOK(t, err)
	_, err = docs.SaveReference(requirements.Reference{ID: "ref", Kind: requirements.URL, Title: "Log", Locator: "https://example.test/log", Provenance: "owner", AccessCondition: "review", Language: "en", TicketIDs: []string{task.ID}}, 0)
	requireOK(t, err)
	draft := RetroDraft{Title: "Review", Body: "Inspect this", SourceIDs: []string{task.ID, run.Binding.ID, done.ID, "decision", "ref"}}
	owner := Actor{OwnerID: "owner"}
	scope := RetroScope{ClassificationID: "scope"}
	start := RetroStart{ID: "review", Scope: scope, Instruction: "review", Draft: draft, AuthorizationDecisionID: "decision"}
	if _, err = p.CreateRetrospective(owner, start, Originals{Documents: requirements.NewProject("other", "", nil)}, testTime); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if _, err = p.CreateRetrospective(Actor{OwnerID: "someone-else"}, start, Originals{Documents: docs}, testTime); !errors.Is(err, ErrForbidden) {
		t.Fatal(err)
	}
	forged := start
	forged.AuthorizationDecisionID = "ordinary"
	for _, actor := range []Actor{owner, {SessionID: "one"}} {
		if _, err := p.CreateRetrospective(actor, forged, Originals{Documents: docs}, testTime); !errors.Is(err, ErrForbidden) {
			t.Fatalf("ordinary decision authorized: %v", err)
		}
	}
	r, err := p.CreateRetrospective(owner, start, Originals{Documents: docs}, testTime)
	requireOK(t, err)
	for i, kind := range []string{"ticket", "execution", "completion", "decision", "reference"} {
		if r.Sources[i].Kind != kind || r.Sources[i].Version == 0 {
			t.Fatal(r.Sources)
		}
	}
	orig := r.SHA256
	r.Sources[0].ID = "other"
	draft.SourceIDs = nil
	draft.Body = "Second revision"
	_, err = p.SaveRetrospective(owner, r.ID, r.Revision, draft, true, docs, testTime)
	requireOK(t, err)
	r, err = p.Retrospective(r.ID, 1)
	requireOK(t, err)
	if r.Sources[0].ID != task.ID || r.SHA256 != orig || r.Body == draft.Body {
		t.Fatal(r)
	}
	proposal := proposalFor(r)
	c, err := p.Propose(owner, "c", proposal, testTime)
	requireOK(t, err)
	c.Evidence[0] = "tampered"
	again, err := p.Propose(owner, "retry", proposal, testTime)
	requireOK(t, err)
	if again.ID != c.ID || again.Evidence[0] == "tampered" || again.SourceSHA256 != orig {
		t.Fatal(again)
	}
	proposal.Key = "other"
	if _, err = p.Propose(owner, "other", proposal, testTime); !errors.Is(err, ErrDuplicateCandidate) {
		t.Fatal(err)
	}
	proposal.Key = c.Key
	proposal.Body = "different"
	if _, err = p.Propose(owner, "other", proposal, testTime); !errors.Is(err, ErrProposalKey) {
		t.Fatal(err)
	}
	rejected, err := p.ReviewCandidate(owner, c.ID, c.Revision, CandidateReview{Decision: "reject", Receipt: "No action"}, Originals{}, testTime)
	requireOK(t, err)
	if rejected.State != "rejected" || rejected.Status != "not_approved" {
		t.Fatal(rejected)
	}
}

func TestOwnerProofRequiresPublishedOriginal(t *testing.T) {
	p := workProject(t, General)
	owner := Actor{OwnerID: "owner"}
	r, err := p.CreateRetrospective(owner, RetroStart{ID: "r", Instruction: "Manual review", Draft: RetroDraft{Title: "Review", Body: "Issue"}}, Originals{}, testTime)
	requireOK(t, err)
	docs := requirements.NewProject("project", "baseline", nil)
	originals := Originals{Documents: docs, RepositoryID: "repo", RepositoryRevision: 1}
	initial, err := docs.Publish("project", 1, "owner", "initial", testTime)
	requireOK(t, err)
	publish := func(body string) requirements.Revision {
		doc, err := docs.Document("project")
		requireOK(t, err)
		doc, err = docs.SaveDraft(doc.ID, doc.Version, requirements.Draft{Body: body})
		requireOK(t, err)
		rev, err := docs.Publish(doc.ID, doc.Version, "owner", "owner edited", testTime)
		requireOK(t, err)
		return rev
	}
	in := proposalFor(r)
	c, err := p.Propose(Actor{SessionID: "one"}, "first", in, testTime)
	requireOK(t, err)
	review := CandidateReview{Decision: "approve", Classification: "execution_rule", Target: Target{Kind: "repository", ID: "repo"}, Receipt: "Make it a rule"}
	if _, err = p.ReviewCandidate(owner, c.ID, c.Revision, review, originals, testTime); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	review.Target = Target{Kind: "instruction", ID: "project"}
	c, err = p.ReviewCandidate(owner, c.ID, c.Revision, review, originals, testTime)
	requireOK(t, err)
	apply := func(c Candidate, rev requirements.Revision, excerpt string) (Candidate, error) {
		return p.ApplyCandidate(owner, c.ID, c.Revision, Implementation{Kind: "publication", Revision: rev.Number, SHA256: rev.SHA256, Excerpt: excerpt, Receipt: "published"}, originals, testTime)
	}
	if _, err = apply(c, initial, "baseline"); !errors.Is(err, ErrNotImplemented) {
		t.Fatal(err)
	}
	updated := publish("new rule")
	if _, err = apply(c, updated, "missing"); !errors.Is(err, ErrNotImplemented) {
		t.Fatal(err)
	}
	first, err := apply(c, updated, "new rule")
	requireOK(t, err)
	in.Key, in.Change, in.Replaces = "revise", "revise", []CandidateRef{{ID: first.ID, Revision: first.Revision}}
	replacement, err := p.Propose(owner, "second", in, testTime)
	requireOK(t, err)
	replacement, err = p.ReviewCandidate(owner, replacement.ID, 1, review, originals, testTime)
	requireOK(t, err)
	if _, err = apply(replacement, publish("new rule and replacement"), "replacement"); !errors.Is(err, ErrNotImplemented) {
		t.Fatal(err)
	}
	_, err = apply(replacement, publish("replacement"), "replacement")
	requireOK(t, err)
	retired, err := p.Candidate(first.ID, 0)
	requireOK(t, err)
	if retired.State != "retired" || retired.SupersededBy != replacement.ID {
		t.Fatal(retired)
	}
	in = proposalFor(r)
	in.Key, in.Body = "repository", "Document this in source"
	c, err = p.Propose(owner, "third", in, testTime)
	requireOK(t, err)
	review.Classification, review.Target = "recommendation", Target{Kind: "repository", ID: "repo"}
	c, err = p.ReviewCandidate(owner, c.ID, 1, review, originals, testTime)
	requireOK(t, err)
	c, err = p.ApplyCandidate(owner, c.ID, c.Revision, Implementation{Kind: "repository_report", Commit: strings.Repeat("a", 40), Path: "README.md", Evidence: "reported", Receipt: "inspect"}, originals, testTime)
	requireOK(t, err)
	if c.State != "approved" || c.Status != "pending_external_verification" {
		t.Fatal(c)
	}
}
