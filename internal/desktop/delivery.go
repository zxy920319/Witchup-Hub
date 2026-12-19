package desktop

import (
	"bytes"
	"encoding/json"

	"github.com/google/uuid"
)

// Delivery is locked per execution by the storage adapter. Only the original
// proposal grant may deliver a job. Newer grants can acknowledge evidence only.
type Delivery struct {
	Current                     *Grant
	Original                    *Request
	AgentGrant                  uuid.UUID
	Withdrawn, Cancel, Declined bool
	ModelReserved               bool
	History                     []Evidence
	Challenges                  []ID
}
type Evidence struct {
	Seq   int64
	Event string
}

func (d *Delivery) status(now int64) Status {
	s := Status{Phase: "paired", CancelRequested: d.Cancel}
	if g := d.Current; g != nil {
		s.Epoch = g.Epoch
		s.Available = !d.Withdrawn && now >= g.Issued && now < g.Expires
		s.Phase = "offered"
	}
	if d.Original != nil {
		s.Phase = "dispatched"
	}
	if d.Declined {
		s.Phase = "declined"
		s.Available = false
	}
	if n := len(d.History); n > 0 {
		last := d.History[n-1]
		s.Phase = last.Event
		s.Sequence = last.Seq
	}
	return s
}

func (d *Delivery) Apply(p Plan, op string, body any, agent uuid.UUID, now, until int64) (any, error) {
	s := d.status(now)
	if now >= until || !p.Valid() {
		return nil, Denied
	}
	if d.Declined && op != "status" {
		if op == "decline" && equalGrant(body.(*Grant), d.Current) {
			return s, nil
		}
		return nil, Denied
	}
	switch op {
	case "status":
		return s, nil
	case "cancel":
		if d.Original == nil || s.Phase == "exit_ok" || s.Phase == "uncertain" {
			return nil, Denied
		}
		d.Cancel = true
		return d.status(now), nil
	case "offer":
		v := body.(*Offer)
		if v.Version != 1 || v.Challenge == (ID{}) || v.Target != p.Target {
			return nil, Denied
		}
		expected, _ := json.Marshal(p.Capability)
		if d.Original != nil {
			expected = Recovery(d.Original.Digest())
		}
		if !bytes.Equal(v.Capability, expected) {
			return nil, Denied
		}
		if s.Available {
			if v.Challenge == d.Current.Offer.Challenge {
				return d.Current, nil
			}
			return nil, Denied
		}
		for _, old := range d.Challenges {
			if old == v.Challenge {
				return nil, Denied
			}
		}
		if len(d.Challenges) >= 32 {
			return nil, Denied
		}
		d.Challenges = append(d.Challenges, v.Challenge)
		d.Current = &Grant{*v, uuid.New(), s.Epoch + 1, now, min(now+120, until)}
		d.Withdrawn = false
		return d.Current, nil
	case "dispatch":
		if agent == uuid.Nil || d.Cancel || !s.Available || *body.(*Plan) != p {
			return nil, Denied
		}
		if d.Original == nil {
			d.AgentGrant = agent
			d.Original = &Request{*d.Current, p.Request, p.Approval, p.Worktree, p.Baseline, p.Input}
		}
		return d.status(now), nil
	case "model-once":
		// Refuse ambiguous replays even with the original lease. A lost
		// response must be reconciled, never used to issue a second call.
		v := body.(*Request)
		if agent != uuid.Nil || d.AgentGrant == uuid.Nil || d.ModelReserved || !s.Available || d.Cancel ||
			s.Phase != "launch" || p.Capability != "dsh_proposal" || d.Original == nil ||
			!equalGrant(&v.Grant, d.Current) || v.Digest() != d.Original.Digest() ||
			v.Request != p.Request || v.Approval != p.Approval || v.Input != p.Input ||
			v.Baseline != p.Baseline || v.Worktree != p.Worktree || v.Grant.Offer.Target != p.Target {
			return nil, Denied
		}
		d.ModelReserved = true
		return Reservation{*v}, nil
	case "decline":
		if !s.Available || d.Cancel || d.Original == nil || d.Original.Grant.Epoch != s.Epoch || len(d.History) != 0 || !equalGrant(body.(*Grant), d.Current) {
			return nil, Denied
		}
		d.Declined = true
		d.Withdrawn = true
		return d.status(now), nil
	case "poll", "withdraw":
		if !s.Available || !equalGrant(body.(*Grant), d.Current) {
			return nil, Denied
		}
		if op == "withdraw" {
			d.Withdrawn = true
			return d.status(now), nil
		}
		if d.Cancel || d.Original == nil || d.Original.Grant.Epoch != s.Epoch || s.Phase == "exit_ok" || s.Phase == "uncertain" || s.Phase == "stopped" {
			return s, nil
		}
		return d.Original, nil
	case "receipt":
		r := body.(*Receipt)
		if !s.Available || d.Original == nil || r.Target != p.Target || r.Lease != d.Current.Lease || r.Epoch != s.Epoch || r.SourceLease != d.Original.Grant.Lease || r.SourceEpoch != d.Original.Grant.Epoch || r.Request != p.Request || r.Seq <= 0 {
			return nil, Denied
		}
		for _, old := range d.History {
			if old.Seq == r.Seq && old.Event == r.Event {
				return r, nil
			}
		}
		if r.Seq <= s.Sequence || !transition(s.Phase, r.Event, d.Cancel) {
			return nil, Denied
		}
		d.History = append(d.History, Evidence{r.Seq, r.Event})
		return r, nil
	}
	return nil, Denied
}
func equalGrant(a, b *Grant) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return bytes.Equal(x, y)
}
func transition(phase, event string, cancelled bool) bool {
	switch phase {
	case "dispatched", "intent", "approved", "launch", "result":
	default:
		return false
	}
	if event == "stopped" || event == "uncertain" {
		return true
	}
	if cancelled {
		return false
	}
	switch phase {
	case "dispatched":
		return event == "intent"
	case "intent":
		return event == "approved"
	case "approved":
		return event == "launch"
	case "launch":
		return event == "result"
	case "result":
		return event == "exit_ok"
	}
	return false
}

// Parse derives scope exclusively from the operation's typed input.
func Parse(op string, data []byte) (Target, any, error) {
	var dst any
	var t Target
	switch op {
	case "pair":
		dst = new(Pair)
	case "offer":
		dst = new(Offer)
	case "withdraw", "poll", "decline":
		dst = new(Grant)
	case "dispatch":
		dst = new(Plan)
	case "status", "cancel", "revoke":
		dst = &t
	case "model-once":
		dst = new(Request)
	case "receipt":
		dst = new(Receipt)
	default:
		return t, nil, Denied
	}
	if Decode(data, dst) != nil {
		return t, nil, Denied
	}
	switch v := dst.(type) {
	case *Pair:
		t = v.Plan.Target
	case *Plan:
		t = v.Target
	case *Offer:
		t = v.Target
	case *Grant:
		t = v.Offer.Target
	case *Request:
		t = v.Grant.Offer.Target
	case *Receipt:
		t = v.Target
	}
	return t, dst, nil
}
