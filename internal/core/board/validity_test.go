package board

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestCurrentValidity(t *testing.T) {
	p := workProject(t, Code)
	ticket, err := p.AddTicket(Ticket{ID: "code", Title: "Code"})
	requireOK(t, err)
	run, current := startWork(t, p, ticket, currentWork(ticket, "rules"), "one")
	agent := Actor{SessionID: "one"}
	done, err := p.Complete(runMatch(t, p, run), agent, codeSubmission(run), current, &testResultEvidence{})
	requireOK(t, err)
	view := func() DeliveryView {
		v, err := p.Delivery(ticket.ID, done.ID, current.Repository)
		requireOK(t, err)
		return v
	}
	at := done.SubmittedAt.Add(time.Minute)
	change := CanonicalChange{ID: "push", TicketID: ticket.ID, CompletionID: done.ID, Tip: strings.Repeat("c", 40), Reference: "push ref", Target: done.IntegrationTarget, At: at, Kind: OrdinaryCommit}
	requireOK(t, p.ObserveChange(change))
	if v := view(); !v.Current || v.Validity != "unknown" || v.Deployment.State != "unknown" || v.Runtime.State != "unknown" {
		t.Fatal(v)
	}
	change.Kind = ExplicitRevert
	change.RevertedSHA = strings.Repeat("d", 40)
	requireOK(t, p.ObserveChange(change))
	if view().Validity != "unknown" {
		t.Fatal("unrelated revert")
	}
	change.RevertedSHA = done.Result.ResultCommit
	requireOK(t, p.ObserveChange(change))
	change.Kind = OrdinaryCommit
	requireOK(t, p.ObserveChange(change))
	if v := view(); !v.Current || v.Validity != "review_required" || v.Integration.State != "confirmed_merged" {
		t.Fatal(v)
	}
	match := func() TicketMatch { card, err := p.Ticket(ticket.ID); requireOK(t, err); return ticketMatch(card) }
	in := DeliveryInput{ID: "run", CompletionID: done.ID, At: at, Dimension: Runtime, State: "observed_running", Evidence: "owner console"}
	if !errors.Is(p.ConfirmDelivery(match(), agent, in, current), ErrForbidden) {
		t.Fatal("agent confirmation")
	}
	owner := Actor{OwnerID: "owner"}
	requireOK(t, p.ConfirmDelivery(match(), owner, in, current))
	if v := view(); v.Runtime.Source != "owner_confirmed" || v.Runtime.ActorID != "owner" || v.Deployment.State != "unknown" || v.Validity != "review_required" {
		t.Fatal(v)
	}
	in.ID, in.Dimension, in.State, in.Reason = "decision", Validity, "regressed", "confirmed effect"
	requireOK(t, p.ConfirmDelivery(match(), owner, in, current))
	if v := view(); v.Validity != "regressed" || !v.Current {
		t.Fatal(v)
	}
	history, err := p.DeliveryHistory(ticket.ID)
	requireOK(t, err)
	if len(history) != 3 || history[0].State != "review_required" || history[2].State != "regressed" {
		t.Fatal(history)
	}
	original, err := p.Completion(ticket.ID, done.ID)
	requireOK(t, err)
	if !original.IntegrationVerified || original.Result.ResultCommit != done.Result.ResultCommit {
		t.Fatal("overwritten completion")
	}
}
