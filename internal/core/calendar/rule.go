package calendar

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

type weekdaySpec struct {
	day     time.Weekday
	ordinal int
}

type rule struct {
	frequency       string
	interval, count int
	until           time.Time
	weekdays        []weekdaySpec
}

func parseRule(e Entry) (rule, error) {
	r := rule{interval: 1}
	if e.Start.Year() < 1 || e.Start.Year() > 9999 {
		return r, fmt.Errorf("RRULE requires a four-digit start year")
	}
	if len(e.Recurrence) > 1024 {
		return r, fmt.Errorf("RRULE exceeds 1024 bytes")
	}
	seen := map[string]bool{}
	raw := strings.TrimPrefix(strings.ToUpper(e.Recurrence), "RRULE:")
	for _, part := range strings.Split(raw, ";") {
		key, value, ok := strings.Cut(part, "=")
		if !ok || value == "" || seen[key] {
			return r, fmt.Errorf("invalid or duplicate RRULE part %q", key)
		}
		seen[key] = true
		switch key {
		case "FREQ":
			switch value {
			case "DAILY", "WEEKLY", "MONTHLY":
				r.frequency = value
			default:
				return r, fmt.Errorf("unsupported RRULE frequency %q", value)
			}
		case "COUNT", "INTERVAL":
			n, err := strconv.ParseUint(value, 10, 31)
			if err != nil || n == 0 {
				return r, fmt.Errorf("invalid RRULE %s", key)
			}
			if key == "COUNT" {
				r.count = int(n)
			} else {
				r.interval = int(n)
			}
		case "UNTIL":
			layout := "20060102T150405Z"
			if e.AllDay {
				layout = "20060102"
			}
			v, err := time.Parse(layout, value)
			if err != nil || v.Format(layout) != value || v.Year() < 1 || v.IsZero() {
				return r, fmt.Errorf("invalid RRULE UNTIL, expected %s", layout)
			}
			r.until = v
		case "BYDAY":
			for _, token := range strings.Split(value, ",") {
				d, err := parseDay(token)
				if err != nil {
					return r, err
				}
				r.weekdays = append(r.weekdays, d)
			}
		default:
			return r, fmt.Errorf("unsupported RRULE part %q", key)
		}
	}
	if r.frequency == "" {
		return r, fmt.Errorf("RRULE requires FREQ")
	}
	if seen["COUNT"] && seen["UNTIL"] {
		return r, fmt.Errorf("RRULE COUNT and UNTIL are mutually exclusive")
	}
	for _, d := range r.weekdays {
		if d.ordinal != 0 && r.frequency != "MONTHLY" {
			return r, fmt.Errorf("ordinal BYDAY requires MONTHLY")
		}
	}
	if !r.matchesDay(e.Start) {
		return r, fmt.Errorf("start does not match RRULE BYDAY")
	}
	return r, nil
}

func parseDay(token string) (weekdaySpec, error) {
	days := map[string]time.Weekday{"MO": time.Monday, "TU": time.Tuesday, "WE": time.Wednesday, "TH": time.Thursday, "FR": time.Friday, "SA": time.Saturday, "SU": time.Sunday}
	invalid := fmt.Errorf("invalid RRULE BYDAY %q", token)
	if len(token) < 2 {
		return weekdaySpec{}, invalid
	}
	day, ok := days[token[len(token)-2:]]
	if !ok {
		return weekdaySpec{}, invalid
	}
	d := weekdaySpec{day: day}
	if len(token) > 2 {
		prefix := token[:len(token)-2]
		n, err := strconv.Atoi(prefix)
		if err != nil || len(strings.TrimLeft(prefix, "+-")) > 2 || n == 0 || n < -5 || n > 5 {
			return d, invalid
		}
		d.ordinal = n
	}
	return d, nil
}

func (r rule) matchesDay(date time.Time) bool {
	if len(r.weekdays) == 0 {
		return true
	}
	for _, d := range r.weekdays {
		if d.day != date.Weekday() {
			continue
		}
		if d.ordinal == 0 || d.ordinal == (date.Day()-1)/7+1 {
			return true
		}
		if d.ordinal < 0 {
			last := time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, time.UTC)
			if -d.ordinal == (last.Day()-date.Day())/7+1 {
				return true
			}
		}
	}
	return false
}

// Evaluate civil days, never add a month to a date like January 31.
func (r rule) matches(start, date time.Time, elapsed int) bool {
	period := elapsed
	switch r.frequency {
	case "WEEKLY":
		period = (elapsed + (int(start.Weekday())+6)%7) / 7
		if len(r.weekdays) == 0 && date.Weekday() != start.Weekday() {
			return false
		}
	case "MONTHLY":
		period = (date.Year()-start.Year())*12 + int(date.Month()-start.Month())
		if len(r.weekdays) == 0 && date.Day() != start.Day() {
			return false
		}
	}
	return period%r.interval == 0 && r.matchesDay(date)
}
