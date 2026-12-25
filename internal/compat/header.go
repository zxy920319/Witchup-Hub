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

// SingleHeader accepts the WuMode header or the matching Witchup header.
// Both names together, or more than one value, are rejected.
func SingleHeader(r *http.Request, current, legacy, want string) bool {
	values := headerValues(r, current, legacy)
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
