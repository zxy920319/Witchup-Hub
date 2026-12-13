package calendar

import (
	"fmt"
	"strings"
	"time"
)

// AgendaEvent represents one materialized instance. Dates are exclusive
// at the end. Timed entries use the same gap and fold rules as reminders.
type AgendaEvent struct {
	UID, Title, Start, End, Zone, Status string
	Sequence                             int64
	AllDay                               bool
}

func FeedTime(civil, zone string, allDay bool) (string, error) {
	if civil == "" {
		return "", nil
	}
	local, err := time.Parse("2006-01-02T15:04:05.999999", civil)
	if err != nil {
		return "", err
	}
	if allDay {
		return local.Format(time.DateOnly), nil
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return "", err
	}
	instant, err := resolve(local, loc)
	if err != nil {
		return "", err
	}
	return instant.UTC().Format(time.RFC3339), nil
}

func ICS(events []AgendaEvent, now time.Time) string {
	var out strings.Builder
	line := func(s string) {
		size := 0
		for _, r := range s {
			n := len(string(r))
			if size+n > 75 {
				out.WriteString("\r\n ")
				size = 1
			}
			out.WriteRune(r)
			size += n
		}
		out.WriteString("\r\n")
	}
	escape := strings.NewReplacer("\\", "\\\\", ";", "\\;", ",", "\\,", "\r\n", "\\n", "\n", "\\n", "\r", "\\n")
	date := strings.NewReplacer("-", "", ":", "")
	line("BEGIN:VCALENDAR")
	line("VERSION:2.0")
	line("PRODID:-//Witchup//Calendar//EN")
	line("CALSCALE:GREGORIAN")
	for _, e := range events {
		line("BEGIN:VEVENT")
		line("UID:" + e.UID)
		line(fmt.Sprintf("SEQUENCE:%d", e.Sequence))
		line("DTSTAMP:" + now.UTC().Format("20060102T150405Z"))
		prefix := ":"
		if e.AllDay {
			prefix = ";VALUE=DATE:"
		}
		line("DTSTART" + prefix + date.Replace(e.Start))
		if e.End != "" {
			line("DTEND" + prefix + date.Replace(e.End))
		}
		line("SUMMARY:" + escape.Replace(e.Title))
		if e.Status == "skipped" || e.Status == "completed" {
			line("STATUS:CANCELLED")
			line("TRANSP:TRANSPARENT")
		}
		line("END:VEVENT")
	}
	line("END:VCALENDAR")
	return out.String()
}
