package calendar

import (
	"testing"
	"time"
)

func TestEntry(t *testing.T) {
	start := time.Date(2026, 3, 29, 0, 0, 0, 0, time.UTC)
	event := Entry{Kind: Event, Title: "Conference", Zone: "Europe/London", Start: start, End: start.AddDate(0, 0, 1), AllDay: true}
	task := Entry{Kind: PersonalTask, Title: "Pack", Zone: "UTC", Start: start.Add(time.Hour)}
	series := task
	series.Kind = RecurringTask
	series.Recurrence = "FREQ=WEEKLY"
	for _, entry := range []Entry{event, task, series} {
		if err := entry.Validate(); err != nil {
			t.Fatal(err)
		}
	}
	for name, change := range map[string]func(*Entry){
		"duplicate ticket": func(e *Entry) { e.Kind = "ticket_due"; e.End = time.Time{} },
		"task interval":    func(e *Entry) { e.Kind = PersonalTask },
		"implicit zone":    func(e *Entry) { e.Zone = "Local" },
		"unknown zone":     func(e *Entry) { e.Zone = "Bad/Zone" },
		"timed end":        func(e *Entry) { e.End = e.End.Add(time.Second) },
		"empty interval":   func(e *Entry) { e.End = e.Start },
		"missing start":    func(e *Entry) { e.Start = time.Time{} },
		"event series":     func(e *Entry) { e.Recurrence = "FREQ=DAILY" },
		"empty rule":       func(e *Entry) { e.Kind = RecurringTask; e.End = time.Time{}; e.Recurrence = " " },
	} {
		e := event
		change(&e)
		if e.Validate() == nil {
			t.Errorf("accepted %s", name)
		}
	}
}
