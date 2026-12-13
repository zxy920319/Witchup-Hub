package calendar

import (
	"strings"
	"testing"
	"time"
)

func civil(s string) time.Time {
	v, err := time.Parse("2006-01-02 15:04", s)
	if err != nil {
		panic(err)
	}
	return v
}
func recurring(start, rule string) Entry {
	return Entry{Title: "Routine", Kind: RecurringTask, Start: civil(start), Zone: "Europe/Dublin", Recurrence: rule}
}
func TestExpansion(t *testing.T) {
	for _, tc := range []struct {
		start, rule, from, want string
		days                    int
	}{
		{"2026-03-28", "FREQ=DAILY;COUNT=3", "2026-03-29", "2026-03-29 2026-03-30", 30},
		{"2026-03-28", "FREQ=DAILY;INTERVAL=2", "2026-03-28", "2026-03-28 2026-03-30", 4},
		{"2026-03-27", "FREQ=DAILY;BYDAY=MO,FR;COUNT=2", "2026-03-27", "2026-03-27 2026-03-30", 30},
		{"2026-03-25", "FREQ=WEEKLY;INTERVAL=2;BYDAY=MO,WE;COUNT=3", "2026-03-25", "2026-03-25 2026-04-06 2026-04-08", 30},
		{"2026-03-25", "FREQ=WEEKLY;UNTIL=20260401T083000Z", "2026-03-25", "2026-03-25 2026-04-01", 30},
		{"2026-01-31", "FREQ=MONTHLY;COUNT=3", "2026-01-01", "2026-01-31 2026-03-31 2026-05-31", 180},
		{"2024-01-29", "FREQ=MONTHLY;INTERVAL=1;COUNT=2", "2024-01-01", "2024-01-29 2024-02-29", 90},
		{"2024-01-26", "FREQ=MONTHLY;BYDAY=-1FR;COUNT=2", "2024-01-01", "2024-01-26 2024-02-23", 90},
		{"2024-01-01", "FREQ=MONTHLY;BYDAY=1MO,MO;COUNT=2", "2024-01-01", "2024-01-01 2024-01-08", 30},
	} {
		e := recurring(tc.start+" 09:30", tc.rule)
		out, err := e.Expand(civil(tc.from+" 00:00"), tc.days)
		if err != nil {
			t.Fatal(tc.rule, err)
		}
		var dates []string
		for _, o := range out {
			dates = append(dates, o.Local.Format(time.DateOnly))
		}
		if strings.Join(dates, " ") != tc.want {
			t.Errorf("%s got %v want %s", tc.rule, dates, tc.want)
		}
	}
}

func TestDST(t *testing.T) {
	for _, tc := range []struct{ zone, start, actual, instant string }{
		{"Europe/Dublin", "2026-03-29 01:30", "2026-03-29 02:30", "2026-03-29 01:30"},
		{"Europe/Dublin", "2026-10-25 01:30", "2026-10-25 01:30", "2026-10-25 00:30"},
		{"Australia/Lord_Howe", "2026-10-04 02:15", "2026-10-04 02:45", "2026-10-03 15:45"},
	} {
		e := recurring(tc.start, "FREQ=DAILY")
		e.Zone = tc.zone
		out, err := e.Expand(e.Start.Truncate(24*time.Hour), 2)
		if err != nil || len(out) != 2 {
			t.Fatal(out, err)
		}
		if out[0].Local != e.Start || out[0].ResolvedLocal != civil(tc.actual) || out[0].UTC != civil(tc.instant) || out[1].ResolvedLocal != e.Start.AddDate(0, 0, 1) {
			t.Errorf("%s got %+v", tc.start, out)
		}
	}
}

func TestAllDayRecurrence(t *testing.T) {
	e := recurring("2026-03-29 00:00", "RRULE:FREQ=DAILY;UNTIL=20260330")
	e.AllDay = true
	out, err := e.Expand(e.Start, 30)
	if err != nil || len(out) != 2 || !out[1].UTC.IsZero() || out[1].Local != civil("2026-03-30 00:00") || !out[1].AllDay {
		t.Fatal(out, err)
	}
}

func TestRejectedRules(t *testing.T) {
	for _, rule := range []string{"FREQ=YEARLY", "COUNT=1", "FREQ=DAILY;COUNT=2;UNTIL=20260101T000000Z", "FREQ=WEEKLY;BYDAY=1MO", "FREQ=DAILY;COUNT=0", "FREQ=DAILY;INTERVAL=-2", "FREQ=DAILY;INTERVAL=2147483648", "FREQ=DAILY;COUNT=1;COUNT=2", "FREQ=DAILY;BYDAY=XX", "FREQ=DAILY;BYDAY=TU", "FREQ=MONTHLY;BYDAY=0MO", "FREQ=DAILY;UNTIL=20260230T000000Z", "FREQ=DAILY;UNTIL=20260102", "FREQ=DAILY;BYMONTHDAY=1", "FREQ=DAILY;", "FREQ=DAILY;UNTIL=20260329T010000.1Z"} {
		if err := recurring("2026-03-30 00:00", rule).Validate(); err == nil {
			t.Error("accepted", rule)
		}
	}
	e := recurring("2026-03-30 00:00", "FREQ=DAILY")
	for _, days := range []int{-1, 0, 367} {
		if _, err := e.Expand(e.Start, days); err == nil {
			t.Error(days)
		}
	}
}

func TestWindowBounds(t *testing.T) {
	e := recurring("1900-01-01 09:00", "FREQ=DAILY;COUNT=4")
	from := civil("2026-03-30 00:00")
	if _, err := e.Expand(from, 1); err == nil {
		t.Fatal("unbounded COUNT history")
	}
	e.Recurrence = "freq=daily"
	slots, err := e.Expand(from, MaxHorizonDays)
	if err != nil || len(slots) != MaxHorizonDays || slots[0].Local != from.Add(9*time.Hour) {
		t.Fatal(len(slots), err)
	}
	if _, err := e.Expand(from.Add(time.Hour), 1); err == nil {
		t.Fatal("non-midnight window")
	}
	e.AllDay = true
	e.Start = from
	e.Recurrence = "FREQ=DAILY;UNTIL=20260331T000000Z"
	if e.Validate() == nil {
		t.Fatal("timed UNTIL for all-day series")
	}
}
