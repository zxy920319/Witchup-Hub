package desktop

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func sample() Plan {
	return Plan{Target{ID{1}, ID{2}, ID{3}, ID{4}, ID{5}, ID{6}, ID{7}, 11}, "dsh_proposal", ID{8}, ID{9}, Hash{10}, Hash{11}, Hash{12}}
}
func TestDeclineOnlyBeforeReceipts(t *testing.T) {
	p := sample()
	var s Delivery
	agent := uuid.New()
	o := Offer{1, p.Target, ID{15}, json.RawMessage(`"dsh_proposal"`)}
	apply := func(op string, v any, allow bool) any {
		t.Helper()
		out, err := s.Apply(p, op, v, agent, 50, 1000)
		if (err == nil) != allow {
			t.Fatal(op, err)
		}
		return out
	}
	g := apply("offer", &o, true).(*Grant)
	apply("decline", g, false)
	apply("dispatch", &p, true)
	bad := *g
	bad.Lease = ID{65}
	apply("decline", &bad, false)
	before := s
	for range 2 {
		st := apply("decline", g, true).(Status)
		if st.Phase != "declined" || st.Available || st.Sequence != 0 || st.CancelRequested {
			t.Fatal(st)
		}
	}
	apply("poll", g, false)
	apply("dispatch", &p, false)
	apply("cancel", &p.Target, false)
	apply("offer", &o, false)
	s = before
	apply("receipt", &Receipt{p.Target, g.Lease, 1, 1, g.Lease, p.Request, 1, "intent"}, true)
	apply("decline", g, false)
}
func TestStrictFrames(t *testing.T) {
	p := sample()
	b, _ := json.Marshal(p)
	if _, _, err := Parse("dispatch", b); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{
		strings.Replace(string(b), "[1,0,", "[1,", 1),
		strings.Replace(string(b), "[1,0,", "[1,0,0,", 1),
		strings.Replace(string(b), "revision", "Revision", 1),
		strings.Replace(string(b), "{\"target\"", "{\"command\":true,\"target\"", 1),
		strings.Replace(string(b), "{\"target\"", "{\"target\":{},\"target\"", 1),
		string(b) + "{}",
	} {
		if _, _, err := Parse("dispatch", []byte(bad)); err == nil {
			t.Fatal("not canonical")
		}
	}
}
func TestCancelNotCompletion(t *testing.T) {
	p := sample()
	var s Delivery
	op := func(action string, body any, allow bool) any {
		t.Helper()
		v, err := s.Apply(p, action, body, uuid.Nil, 50, 1000)
		if (err == nil) != allow {
			t.Fatal(action, err)
		}
		return v
	}
	o := Offer{1, p.Target, ID{15}, json.RawMessage(`"dsh_proposal"`)}
	g := op("offer", &o, true).(*Grant)
	if g.Expires != 170 {
		t.Fatal("ttl")
	}
	if _, err := s.Apply(p, "dispatch", &p, uuid.New(), 50, 1000); err != nil {
		t.Fatal(err)
	}
	op("cancel", &p.Target, true)
	if st := op("poll", g, true).(Status); !st.CancelRequested || st.Phase != "dispatched" {
		t.Fatal(st)
	}
	r := Receipt{p.Target, g.Lease, 1, 1, g.Lease, p.Request, 10, "exit_ok"}
	op("receipt", &r, false)
	r.Event = "stopped"
	op("receipt", &r, true)
	op("receipt", &r, true)
	if len(s.History) != 1 || s.status(51).Phase != "stopped" {
		t.Fatal("duplicate")
	}
	r.Seq++
	op("receipt", &r, false)
	if _, err := s.Apply(p, "poll", g, uuid.Nil, 170, 1000); err == nil {
		t.Fatal("expired")
	}
}
func TestNoReissueOrDifferentRecovery(t *testing.T) {
	p := sample()
	var s Delivery
	agent := uuid.New()
	o := Offer{1, p.Target, ID{1}, json.RawMessage(`"dsh_proposal"`)}
	for _, op := range []struct {
		name string
		body any
	}{{"offer", &o}, {"dispatch", &p}, {"dispatch", &p}} {
		if _, err := s.Apply(p, op.name, op.body, agent, 1, 1000); err != nil {
			t.Fatal(err)
		}
	}
	prior := s.Original
	for _, cap := range []json.RawMessage{o.Capability, Recovery(Hash{2}), json.RawMessage(`"codex_proposal"`)} {
		v := Offer{1, p.Target, ID{2}, cap}
		if _, err := s.Apply(p, "offer", &v, uuid.Nil, 122, 1000); err == nil {
			t.Fatal("invalid recovery")
		}
	}
	v := Offer{1, p.Target, ID{2}, Recovery(prior.Digest())}
	g, err := s.Apply(p, "offer", &v, uuid.Nil, 122, 1000)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Apply(p, "poll", g, uuid.Nil, 123, 1000)
	if _, ok := got.(Status); !ok || err != nil || s.Original != prior {
		t.Fatal("redelivered")
	}
}

func TestModelSlotBoundToSingleLiveLaunch(t *testing.T) {
	p := sample()
	var state Delivery
	o := Offer{1, p.Target, ID{1}, json.RawMessage(`"dsh_proposal"`)}
	agent := uuid.New()
	post := func(op string, input any, who uuid.UUID) any {
		t.Helper()
		v, err := state.Apply(p, op, input, who, 2, 1000)
		if err != nil {
			t.Fatal(op, err)
		}
		return v
	}
	g := post("offer", &o, uuid.Nil).(*Grant)
	post("dispatch", &p, agent)
	request := *state.Original
	reject := func(d Delivery, v Request, who uuid.UUID, now int64) {
		t.Helper()
		before, _ := json.Marshal(d)
		if _, err := d.Apply(p, "model-once", &v, who, now, 1000); err == nil {
			t.Fatal("unbound reservation")
		}
		after, _ := json.Marshal(d)
		if string(before) != string(after) {
			t.Fatal("rejection changed state")
		}
	}
	for i, phase := range []string{"intent", "approved", "launch"} {
		reject(state, request, uuid.Nil, 2)
		post("receipt", &Receipt{p.Target, g.Lease, 1, 1, g.Lease, p.Request, int64(i + 1), phase}, uuid.Nil)
	}
	for _, change := range []func(*Request){
		func(v *Request) { v.Input[0]++ }, func(v *Request) { v.Approval[0]++ }, func(v *Request) { v.Request[0]++ },
		func(v *Request) { v.Grant.Epoch++ }, func(v *Request) { v.Baseline[0]++ }, func(v *Request) { v.Worktree[0]++ },
	} {
		v := request
		change(&v)
		reject(state, v, uuid.Nil, 2)
	}
	reject(state, request, agent, 2)
	reject(state, request, uuid.Nil, g.Expires)
	stopped := state
	stopped.Cancel = true
	reject(stopped, request, uuid.Nil, 2)
	stopped = state
	stopped.Withdrawn = true
	reject(stopped, request, uuid.Nil, 2)
	raw, _ := json.Marshal(request)
	target, _, err := Parse("model-once", raw)
	if err != nil || target != p.Target {
		t.Fatal("framing")
	}
	if _, _, err := Parse("model-once", append([]byte(`{"url":"no",`), raw[1:]...)); err == nil {
		t.Fatal("endpoint accepted")
	}
	result := post("model-once", &request, uuid.Nil).(Reservation)
	if result.Reserved.Digest() != request.Digest() || state.status(2).Phase != "launch" {
		t.Fatal("wrong reservation or premature result")
	}
	persisted, _ := json.Marshal(state)
	var reopened Delivery
	if json.Unmarshal(persisted, &reopened) != nil {
		t.Fatal("round trip")
	}
	reject(reopened, request, uuid.Nil, 3)
	post("cancel", &p.Target, agent)
	post("receipt", &Receipt{p.Target, g.Lease, 1, 1, g.Lease, p.Request, 4, "stopped"}, uuid.Nil)
	reject(state, request, uuid.Nil, 3)
}
