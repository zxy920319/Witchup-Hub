package idea

import (
	"errors"
	"strings"
)

type Status string

const (
	Inbox    Status = "Inbox"
	Active   Status = "Active"
	Parked   Status = "Parked"
	Realized Status = "Realized"
	Archived Status = "Archived"
)

type Record struct {
	Original string `json:"original"`
	Title    string `json:"title"`
	Status   Status `json:"status"`
}

func Capture(original, title string) (Record, error) {
	first := strings.TrimSpace(original)
	if first == "" {
		return Record{}, errors.New("idea text is required")
	}
	title = strings.TrimSpace(title)
	if title == "" {
		if end := strings.IndexAny(first, "\r\n"); end >= 0 {
			first = first[:end]
		}
		line := []rune(strings.TrimSpace(first))
		title = string(line[:min(len(line), 80)])
	}
	return Record{Original: original, Title: title, Status: Inbox}, nil
}

func (r *Record) SetStatus(next Status) error {
	switch next {
	case Inbox, Active, Parked, Realized, Archived:
		r.Status = next
		return nil
	default:
		return errors.New("unknown idea status")
	}
}
