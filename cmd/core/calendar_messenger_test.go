package main

import (
	"testing"
	"time"
)

func TestWasteClock(t *testing.T) {
	for day, stamp := range map[string]string{"2026-03-30": "2026-03-29T18:00:00Z", "2026-10-26": "2026-10-25T19:00:00Z"} {
		due, end, err := wasteTimes(day)
		if err != nil || due.Format(time.RFC3339) != stamp || end.Sub(due) != 5*time.Hour {
			t.Fatal(day, due, end, err)
		}
	}
}
