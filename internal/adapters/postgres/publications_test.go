package postgres

import (
	"strings"
	"testing"
)

func TestPublicationBudget(t *testing.T) {
	const begin = `{"instruction":{"id":"a","revision":1,"sha256":"digest","body":"`
	const end = `"},"specs":[]}`
	raw := begin + strings.Repeat("x", snapshotBudget-len(begin)-len(end)) + end
	if got, e := compactPublications(raw); e != nil || got != raw {
		t.Fatal("boundary changed")
	}
	for _, extra := range []string{"x", `中文\n\"`} {
		larger := strings.Replace(raw, begin, begin+extra, 1)
		got, e := compactPublications(larger)
		if e != nil || len(got) > snapshotBudget || strings.Contains(got, `"body":`) || !strings.Contains(got, `"body_bytes":`) {
			t.Fatal("missing reference", e)
		}
	}
}
