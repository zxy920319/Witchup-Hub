package postgres

import (
	"strings"
	"testing"
)

func TestGoalReviewScope(t *testing.T) {
	old := `{"instruction":{},"specs":[],"ancestors":[{"ticket_id":"p","task_version":1,"definition":{"goal":"old","description":"scope"}}]}`
	next := strings.Replace(strings.Replace(old, "old", "new", 1), `version":1`, `version":2`, 1)
	if !samePublishedContent(old, withoutUnrelatedGoals(old, next)) {
		t.Fatal("unrelated goal changed execution")
	}
	linked := strings.Replace(next, "{", `{"goal_reference":{"ticket_id":"p"},`, 1)
	if withoutUnrelatedGoals(old, linked) != linked {
		t.Fatal("referenced goal must be reviewed")
	}
	changed := strings.Replace(next, "scope", "new scope", 1)
	if withoutUnrelatedGoals(old, changed) != changed {
		t.Fatal("scope change must be reviewed")
	}
}
