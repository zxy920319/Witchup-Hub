package idea

import (
	"strings"
	"testing"
)

func TestCapture(t *testing.T) {
	long := strings.Repeat("想", 79) + "🌱"
	for _, tc := range []struct{ raw, title, want string }{
		{" \r\n  起点 \r\n理由", "", "起点"},
		{long + "余", " ", long},
		{"原文", " 新标题 ", "新标题"},
	} {
		got, err := Capture(tc.raw, tc.title)
		if err != nil || got.Original != tc.raw || got.Title != tc.want || got.Status != Inbox {
			t.Errorf("%+v: %v", got, err)
		}
	}
	if _, err := Capture("　\t\n", "标题"); err == nil {
		t.Fatal("accepted blank idea")
	}
}

func TestAllStatusTransitions(t *testing.T) {
	states := []Status{Inbox, Active, Parked, Realized, Archived}
	for _, from := range states {
		for _, to := range states {
			r := Record{Status: from}
			if err := r.SetStatus(to); err != nil || r.Status != to {
				t.Fatalf("%s to %s: %v", from, to, err)
			}
			if err := r.SetStatus("Done"); err == nil || r.Status != to {
				t.Fatal("invalid transition changed record")
			}
		}
	}
}
