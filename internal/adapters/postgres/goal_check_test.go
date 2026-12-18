package postgres

import (
	"encoding/json"
	"testing"
)

func TestParentAndReferencedGoalEvidence(t *testing.T) {
	for _, raw := range []string{
		`{"leaf":false,"ticket":{"definition":{"goal":"Family can read files"}}}`,
		`{"leaf":true,"ticket":{"definition":{"goal_source":"parent"}},"goal_reference":{"applicable":true}}`,
	} {
		var r Requirements
		if err := json.Unmarshal([]byte(raw), &r); err != nil {
			t.Fatal(err)
		}
		e := map[string]string{"goal.status": "achieved", "goal.result": "WebDAV read", "goal.evidence": "Matched file contents", "goal.gaps": "none"}
		if n, ok := r.goalEvidence(e); !ok || n != 4 {
			t.Fatal("valid verification rejected")
		}
		for k, v := range e {
			e[k] = " "
			if _, ok := r.goalEvidence(e); ok {
				t.Fatal("missing", k)
			}
			e[k] = v
		}
		e["goal.status"] = "unverified"
		if _, ok := r.goalEvidence(e); ok {
			t.Fatal("unverified result accepted")
		}
		if r.GoalReference != nil {
			r.GoalReference.Applicable = false
			e["goal.status"] = "achieved"
			if _, ok := r.goalEvidence(e); ok {
				t.Fatal("stale reference accepted")
			}
		}
	}
}
