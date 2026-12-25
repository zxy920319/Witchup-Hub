package compat

import "net/http"

const (
	VersionHeader       = "WuMode-Version"
	LegacyVersionHeader = "Witchup-Version"
	NativeHeader        = "WuMode-Native"
	LegacyNativeHeader  = "Witchup-Native"
	TicketKeyHeader     = "WuMode-Ticket-Key"
	LegacyTicketKey     = "Witchup-Ticket-Key"
	ProjectHeader       = "X-WuMode-Project"
	LegacyProjectHeader = "X-Witchup-Project"
	EntryHeader         = "X-WuMode-Entry"
	LegacyEntryHeader   = "X-Witchup-Entry"
)

func headerValues(r *http.Request, names ...string) []string {
	var values []string
	for _, name := range names {
		values = append(values, r.Header.Values(name)...)
	}
	return values
}

// SingleHeader accepts one value under either name, or the same single value
// under both names during the upgrade. New clients may send both aliases so
// they keep working with a server that has not been upgraded yet. Duplicate
// values under one name and conflicting alias values are rejected.
func SingleHeader(r *http.Request, current, legacy, want string) bool {
	currentValues := r.Header.Values(current)
	legacyValues := r.Header.Values(legacy)
	if len(currentValues) > 0 && len(legacyValues) > 0 {
		return len(currentValues) == 1 && len(legacyValues) == 1 &&
			currentValues[0] == want && legacyValues[0] == want
	}
	values := append(currentValues, legacyValues...)
	return len(values) == 1 && values[0] == want
}

// Header returns the WuMode value when present, otherwise the Witchup value.
func Header(r *http.Request, current, legacy string) string {
	if v := r.Header.Get(current); v != "" {
		return v
	}
	return r.Header.Get(legacy)
}

// HeaderCount counts values under either the current or legacy name.
func HeaderCount(r *http.Request, current, legacy string) int {
	return len(headerValues(r, current, legacy))
}

// SetHeader emits both names so an installed client that has not upgraded can
// still read the response. New clients prefer the WuMode name.
func SetHeader(h http.Header, current, legacy, value string) {
	h.Set(current, value)
	h.Set(legacy, value)
}
