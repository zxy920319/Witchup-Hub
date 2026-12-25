package postgres

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/zxy920319/WuMode-Hub/internal/core/fulfillment"
)

func TestRuntimeOutcome(t *testing.T) {
	sid, snap := uuid.New(), uuid.New()
	target := CheckTarget{Method: "runtime", Environment: "production", Product: "NAS", Version: "v2"}
	unit := fulfillment.Unit{Target: fulfillment.Target{Kind: "service", Environment: "production"}, Version: "v2", Stage: "delivered", Evidence: "returned file bytes match"}
	good := checkReceipt{Method: "runtime", Environment: "production", Version: "v2", Session: sid, Snapshot: snap, Result: "passed", Evidence: unit.Evidence}
	check := func(p checkReceipt, u fulfillment.Unit, want bool) {
		t.Helper()
		raw, _ := json.Marshal(p)
		if gap := target.gap(string(raw), sid, snap, u); (gap == "") != want {
			t.Fatalf("unexpected check %v %v %s", p, u, gap)
		}
	}
	check(good, unit, true)
	for _, change := range []func(*checkReceipt){
		func(p *checkReceipt) { p.Method = "automated" }, func(p *checkReceipt) { p.Environment = "isolated" },
		func(p *checkReceipt) { p.Session = uuid.New() }, func(p *checkReceipt) { p.Snapshot = uuid.New() },
		func(p *checkReceipt) { p.Version = "v1" }, func(p *checkReceipt) { p.Result = "failed" },
		func(p *checkReceipt) { p.Result = "not_run" }, func(p *checkReceipt) { p.Evidence = "healthy" },
		func(p *checkReceipt) { p.Result = "waived" },
	} {
		p := good
		change(&p)
		check(p, unit, false)
	}
	for _, change := range []func(*fulfillment.Unit){
		func(u *fulfillment.Unit) { u.Version = "v1" }, func(u *fulfillment.Unit) { u.Target.Environment = "isolated" },
		func(u *fulfillment.Unit) { u.Stage = "running" }, func(u *fulfillment.Unit) { u.Stage = "failed" },
	} {
		u := unit
		change(&u)
		check(good, u, false)
	}
	unit.Stage, unit.Exception = "exempt", "waive"
	check(good, unit, false)
	good.Result = "waived"
	check(good, unit, true)
}

func TestAgentCannotApproveMixedCheck(t *testing.T) {
	var req Requirements
	if err := json.Unmarshal([]byte(`{"ticket":{"definition":{"acceptance":[{"id":"AC-1","verification":"mixed","required":true}]}}}`), &req); err != nil {
		t.Fatal(err)
	}
	if err := new(Queries).CheckOutcome(context.Background(), RemoteContextParams{}, req, uuid.New(), uuid.New(), map[string]string{"AC-1": "owner confirmed"}); err == nil {
		t.Fatal("self approval")
	}
}
