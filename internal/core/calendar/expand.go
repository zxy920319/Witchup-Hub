package calendar

import (
	"fmt"
	"time"
)

// Slot preserves the requested wall time separately from the wall time
// observed after a gap. All-day slots carry a date only and have zero UTC.
type Slot struct {
	Local, ResolvedLocal, UTC time.Time
	AllDay                    bool
}

const (
	DefaultHorizonDays  = 30
	MaxHorizonDays      = 366
	maxCountHistoryDays = 36600
)

// Expand returns occurrences whose original civil dates fall in the
// half-open window starting at from (UTC midnight as a civil container).
func (e Entry) Expand(from time.Time, days int) ([]Slot, error) {
	if e.Kind != RecurringTask {
		return nil, fmt.Errorf("expansion requires a recurring task")
	}
	if err := e.validateFields(); err != nil {
		return nil, err
	}
	r, err := parseRule(e)
	if err != nil {
		return nil, err
	}
	if days < 1 || days > MaxHorizonDays || from.Location() != time.UTC || from != from.Truncate(24*time.Hour) || from.Year() < 1 || from.Year() > 9999 {
		return nil, fmt.Errorf("invalid civil window, expected midnight and 1..%d days", MaxHorizonDays)
	}
	loc, err := time.LoadLocation(e.Zone)
	if err != nil {
		return nil, err
	}
	end := from.AddDate(0, 0, days)
	if end.After(time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)) {
		return nil, fmt.Errorf("window exceeds supported calendar")
	}
	startDay := e.Start.Truncate(24 * time.Hour)
	// COUNT includes matching dates before the window. Without COUNT, jump
	// directly to the requested date, keeping the original interval phase.
	elapsed := 0
	if from.After(startDay) {
		offset := (from.Unix() - startDay.Unix()) / 86400
		if r.count == 0 {
			elapsed = int(offset)
		} else if offset > maxCountHistoryDays {
			return nil, fmt.Errorf("RRULE COUNT history exceeds %d days", maxCountHistoryDays)
		}
	}
	var slots []Slot
	matched := 0
	for date := e.Start.AddDate(0, 0, elapsed); date.Before(end); date = date.AddDate(0, 0, 1) {
		match := r.matches(e.Start, date, elapsed)
		elapsed++
		if !match {
			continue
		}
		matched++
		if r.count > 0 && matched > r.count {
			break
		}
		if date.Before(from) {
			continue
		}
		slot := Slot{Local: date, ResolvedLocal: date, AllDay: e.AllDay}
		limitValue := date
		if !e.AllDay {
			slot.UTC, err = resolve(date, loc)
			if err != nil {
				return nil, err
			}
			slot.ResolvedLocal = wall(slot.UTC, loc)
			limitValue = slot.UTC
		}
		if r.until.IsZero() || !limitValue.After(r.until) {
			slots = append(slots, slot)
		}
	}
	return slots, nil
}

func wall(instant time.Time, loc *time.Location) time.Time {
	_, offset := instant.In(loc).Zone()
	return instant.UTC().Add(time.Duration(offset) * time.Second)
}

// Inspect the actual offset intervals around the requested civil time in
// chronological order. The first valid instant wins a fold. In a gap the
// pre-transition offset moves the result forward by the exact offset change.
func resolve(local time.Time, loc *time.Location) (time.Time, error) {
	const reach = 26 * time.Hour
	for cursor := local.Add(-reach); !cursor.After(local.Add(reach)); {
		zoned := cursor.In(loc)
		_, offset := zoned.Zone()
		candidate := local.Add(-time.Duration(offset) * time.Second)
		if wall(candidate, loc) == local {
			return candidate, nil
		}
		_, end := zoned.ZoneBounds()
		if end.IsZero() || !end.After(cursor) {
			break
		}
		if !candidate.Before(end) && local.Before(wall(end, loc)) {
			return candidate, nil
		}
		cursor = end.UTC()
	}
	return time.Time{}, fmt.Errorf("cannot resolve civil time in %s", loc)
}
