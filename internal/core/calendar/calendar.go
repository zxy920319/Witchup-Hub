// Package calendar defines civil calendar entries. Ticket due dates remain
// ticket fields and cannot be created as independent calendar entries.
package calendar

import (
	"errors"
	"strings"
	"time"
	_ "time/tzdata" // Keep IANA validation available on self-hosted Windows builds.
)

type Kind string

const (
	Event         Kind = "event"
	PersonalTask  Kind = "personal_task"
	RecurringTask Kind = "recurring_task"
)

// Entry carries wall-clock values before time-zone resolution. UTC is a
// neutral container for the civil fields, not the instant of the event.
// A zero End means no end. All-day ends are exclusive.
type Entry struct {
	Kind                    Kind
	Title, Zone, Recurrence string
	Start, End              time.Time
	AllDay                  bool
}

func (e Entry) Validate() error {
	if err := e.validateFields(); err != nil {
		return err
	}
	if e.Kind == RecurringTask {
		_, err := parseRule(e)
		return err
	}
	return nil
}

func (e Entry) validateFields() error {
	if strings.TrimSpace(e.Title) == "" {
		return errors.New("calendar title required")
	}
	if e.Zone == "" || e.Zone == "Local" {
		return errors.New("explicit calendar time zone required")
	}
	if _, err := time.LoadLocation(e.Zone); err != nil {
		return errors.New("invalid calendar time zone")
	}
	switch e.Kind {
	case Event:
	case PersonalTask, RecurringTask:
		if !e.End.IsZero() {
			return errors.New("tasks have a single scheduled date")
		}
	default:
		return errors.New("invalid calendar entry kind")
	}
	if e.Kind == RecurringTask {
		if strings.TrimSpace(e.Recurrence) == "" {
			return errors.New("series requires recurrence")
		}
	} else if e.Recurrence != "" {
		return errors.New("only a series can recur")
	}
	if e.Start.IsZero() || (!e.End.IsZero() && !e.End.After(e.Start)) {
		return errors.New("invalid calendar interval")
	}
	for _, v := range []time.Time{e.Start, e.End} {
		if v.Location() != time.UTC || v.Nanosecond()%1000 != 0 {
			return errors.New("expected civil fields with microsecond precision")
		}
		if e.AllDay && v != v.Truncate(24*time.Hour) {
			return errors.New("all-day entries require dates")
		}
	}
	return nil
}
