package postgres

import (
	"encoding/json"
	"testing"
)

func TestRemoteCompletionGates(t *testing.T) {
	var r Requirements
	if err := json.Unmarshal([]byte(`{"ready":true,"leaf":true,"ticket":{"type":"general","completion_gate":"work_completed","definition":{"acceptance":[{"id":"AC-1","required":true},{"id":"extra"}]}}}`), &r); err != nil {
		t.Fatal(err)
	}
	proof := map[string]string{"AC-1": "verified"}
	if !r.Check("done", proof) {
		t.Fatal("valid general task")
	}
	for _, bad := range []map[string]string{nil, {"AC-1": " "}, {"extra": "only optional"}, {"AC-1": "ok", "unknown": "unexpected"}} {
		if r.Check("done", bad) {
			t.Fatal("invalid evidence")
		}
	}
	if r.Check(" ", proof) {
		t.Fatal("empty summary")
	}
	for _, reject := range []func(*Requirements){
		func(x *Requirements) { x.Leaf = false }, func(x *Requirements) { x.Ready = nil },
		func(x *Requirements) { x.Ticket.Type = "code" }, func(x *Requirements) { x.Ticket.Gate = "merged" },
	} {
		a := r
		reject(&a)
		if a.Check("done", proof) {
			t.Fatal("gate bypass")
		}
	}
}
