package desktop

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

func TestHandoffNeedsTerminalReceiptAndWithdrawal(t *testing.T) {
	var state Delivery
	if !state.CanHandoff() {
		t.Fatal("unassigned desktop")
	}
	state.Original = &Request{}
	state.Cancel = true
	if state.CanHandoff() {
		t.Fatal("cancel is not a stop")
	}
	state.History = []Evidence{{Seq: 4, Event: "stopped"}}
	if state.CanHandoff() {
		t.Fatal("still leased")
	}
	state.Withdrawn = true
	if !state.CanHandoff() {
		t.Fatal("acknowledged stop")
	}
	state.Cancel = false
	for _, event := range []string{"intent", "approved", "launch", "uncertain", "result", "apply_intent"} {
		state.History[0].Event = event
		if state.CanHandoff() {
			t.Fatal(event)
		}
	}
	state.History[0].Event = "exit_ok"
	if !state.CanHandoff() {
		t.Fatal("normal exit")
	}
	state.ChangeReserved = true
	if state.CanHandoff() {
		t.Fatal("unconfirmed change")
	}
	state.History[0].Event = "verified_change"
	if !state.CanHandoff() {
		t.Fatal("verified change")
	}
}

func TestNativeCheckNeverUpgradesAnExistingOffer(t *testing.T) {
	for _, tool := range []string{"codex_native_check", "dsh_native_check", "agy_native_check", "dsh_api_check", "codex_text", "agy_text", "dsh_api_text"} {
		p := sample()
		p.Capability = tool
		var state Delivery
		agent := uuid.New()
		post := func(op string, v any, who uuid.UUID, want bool) any {
			t.Helper()
			got, err := state.Apply(p, op, v, who, 2, 1000)
			if (err == nil) != want {
				t.Fatalf("%s %s phase %s", tool, op, state.status(2).Phase)
			}
			return got
		}
		offer := Offer{1, p.Target, ID{7}, json.RawMessage(`"dsh_proposal"`)}
		post("offer", &offer, uuid.Nil, false)
		if p.TextTask() {
			offer.Capability = json.RawMessage(`"codex_native_check"`)
			post("offer", &offer, uuid.Nil, false)
		}
		if tool == "dsh_api_check" {
			offer.Capability = json.RawMessage(`"dsh_native_check"`)
			post("offer", &offer, uuid.Nil, false)
		}
		offer.Capability, _ = json.Marshal(tool)
		g := post("offer", &offer, uuid.Nil, true).(*Grant)
		post("dispatch", &p, agent, true)
		ack := func(n int64, kind string, ok bool) {
			post("receipt", &Receipt{p.Target, g.Lease, 1, 1, g.Lease, p.Request, n, kind, nil}, uuid.Nil, ok)
		}
		ack(1, "intent", true)
		ack(2, "approved", true)
		ack(3, "launch", true)
		ack(4, "result", false)
		post("model-once", state.Original, uuid.Nil, true)
		post("model-once", state.Original, uuid.Nil, false)
		ack(4, "result", true)
		ack(5, "exit_ok", true)
		post("apply-once", &Change{*state.Original, Hash{1}}, uuid.Nil, false)
		ack(6, "apply_intent", false)
	}
}
