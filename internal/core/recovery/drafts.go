package recovery

import (
	"regexp"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/zxy920319/WuMode-Hub/internal/core/authority"
	"github.com/zxy920319/WuMode-Hub/internal/core/canonical"
)

const DraftLimit = 2 << 20
const idPart = "[0-9a-f-]{36}"
const longForms = "candidate|candidateproposal|retrospective|retrospectiveticket|retrospectiveboard|reference|card|boardorder|spec|instruction|toolentry|toolreport|executionclaim|executionstart|executionsplit|executionack|lifecycleprogress|lifecycleblock|lifecycleresume|lifecyclestop|lifecyclehandoff|assessmentaction|completioncomplete|completionclosure|completionconfirm|deliveryreport|deliveryconfirm|branching"
const formEnd = "-(new|edit|state):" + idPart + ":(root|" + idPart + ")"

var (
	longKey     = regexp.MustCompile("^(conversation:" + idPart + ":" + idPart + ":(none|" + idPart + ")(:((request:" + idPart + ")|decision(:" + idPart + ")?))?|(" + longForms + ")" + formEnd + ")$")
	shortKey    = regexp.MustCompile("^(new-project|" + idPart + "|(background|node|agent|session|token|credential|toolsync|toolgrant|toolrevoke)" + formEnd + ")$")
	recoveryKey = regexp.MustCompile("^recovery-state:" + idPart + ":" + idPart + "$")
	uuid        = regexp.MustCompile("(?i)^[a-f0-9]{8}-[a-f0-9]{4}-[1-8][a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$")
	sha         = regexp.MustCompile("^[a-f0-9]{64}$")
)

func units(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}

func ValidDraftKey(key string) bool {
	k, ok := strings.CutPrefix(key, "acb:draft:v1:")
	return ok && (longKey.MatchString(k) || shortKey.MatchString(k) || recoveryKey.MatchString(k))
}

func validDraft(key, raw string) bool {
	k, ok := strings.CutPrefix(key, "acb:draft:v1:")
	if !ok {
		return false
	}
	max := 32768
	if longKey.MatchString(k) {
		max = 1500000
	} else if !shortKey.MatchString(k) && !recoveryKey.MatchString(k) {
		return false
	}
	if units(raw) > max {
		return false
	}
	value, err := parse([]byte(raw))
	if err != nil {
		return false
	}
	_, ok = value.(map[string]any)
	return ok && (!recoveryKey.MatchString(k) || validRecovery(value))
}

func count(v any) bool { n := integer(v); return n >= 0 && n <= 100000 }

// Recovery drafts may describe an uncertain write, never contain the bundle.
func validRecovery(v any) bool {
	s := object(v, "version", "phase", "operation", "preview", "report")
	op := object(s["operation"], "method", "path", "key", "preview_hash", "descriptor")
	desc := object(op["descriptor"], "name", "size", "sha256", "bundle_hash")
	preview := object(s["preview"], "schema_version", "preview_hash", "object_count", "warnings", "can_apply")
	hash := str(op["preview_hash"])
	if integer(s["version"]) != 1 || op["method"] != "POST" || op["path"] != "/workspace/import/apply" || !uuid.MatchString(str(op["key"])) || !sha.MatchString(hash) {
		return false
	}
	name, ok := desc["name"].(string)
	if !ok || units(name) > 255 || integer(desc["size"]) < 1 || integer(desc["size"]) > BundleLimit || !sha.MatchString(str(desc["sha256"])) || desc["bundle_hash"] != hash {
		return false
	}
	warnings, ok := preview["warnings"].([]any)
	if !ok || len(warnings) > 20 || integer(preview["schema_version"]) != 2 || preview["preview_hash"] != hash || !count(preview["object_count"]) {
		return false
	}
	if _, ok := preview["can_apply"].(bool); !ok {
		return false
	}
	for _, w := range warnings {
		if msg, ok := w.(string); !ok || units(msg) > 4000 {
			return false
		}
	}
	switch s["phase"] {
	case "prepared", "unknown", "rejected":
		return s["report"] == nil
	case "applied":
		r := object(s["report"], "schema_version", "restored_objects", "sessions_unbound", "executions_stopped", "report_id")
		return integer(r["schema_version"]) == 2 && uuid.MatchString(str(r["report_id"])) && count(r["restored_objects"]) && count(r["sessions_unbound"]) && count(r["executions_stopped"])
	}
	return false
}

// RestoreDrafts validates the entire legacy owner file before exposing any
// strings. Pending commands remain inert, including unknown delivery states.
func RestoreDrafts(a Access, raw []byte) (map[string]string, error) {
	owner, err := a.allow("", authority.OwnerOnly)
	if err != nil {
		return nil, err
	}
	if len(raw) > DraftLimit {
		return nil, ErrLimit
	}
	v, err := parse(raw)
	if err != nil {
		return nil, err
	}
	doc := object(v, "owner", "drafts")
	if doc == nil {
		return nil, ErrInvalid
	}
	if doc["owner"] != owner.ActorID {
		return nil, ErrDenied
	}
	entries, ok := doc["drafts"].(map[string]any)
	if !ok {
		return nil, ErrInvalid
	}
	if len(entries) > 1000 {
		return nil, ErrLimit
	}
	out := make(map[string]string, len(entries))
	for k, v := range entries {
		if !validDraft(k, str(v)) {
			return nil, ErrInvalid
		}
		out[k] = str(v)
	}
	return out, nil
}

// EncodeDrafts keeps the native string envelope including exact pending bodies.
func EncodeDrafts(a Access, entries map[string]string) ([]byte, error) {
	owner, err := a.allow("", authority.OwnerOnly)
	if err != nil {
		return nil, err
	}
	if entries == nil {
		entries = map[string]string{}
	}
	if len(entries) > 1000 {
		return nil, ErrLimit
	}
	size := 0
	values := make(map[string]any, len(entries))
	for k, v := range entries {
		if !utf8.ValidString(k) || !utf8.ValidString(v) {
			return nil, ErrInvalid
		}
		values[k] = v
		size += len(k) + len(v)
		if size > DraftLimit {
			return nil, ErrLimit
		}
	}
	raw, err := canonical.Encode(map[string]any{"owner": owner.ActorID, "drafts": values})
	if err != nil {
		return nil, err
	}
	if _, err = RestoreDrafts(a, raw); err != nil {
		return nil, err
	}
	return raw, nil
}
