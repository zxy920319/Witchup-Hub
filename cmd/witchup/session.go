package main

import (
	"errors"
	"strings"

	"github.com/google/uuid"
)

// sessionNamespace is a fixed UUID used only to map non-Codex identities onto
// the canonical UUID form that shared-device grants already authorize.
var sessionNamespace = uuid.MustParse("7c2e1d90-4b6a-4f18-9e53-0a1b2c3d4e5f")

type sessionIdentity struct {
	Agent  string
	Source string
	Raw    string
	Native string
}

var activeSession sessionIdentity

func canonicalUUID(raw string) (string, bool) {
	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil || id.String() != raw {
		return "", false
	}
	return raw, true
}

func mappedNative(agent, raw string) string {
	return uuid.NewSHA1(sessionNamespace, []byte(agent+"\x00"+raw)).String()
}

func dshLabel(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "dsh:")
	if id, ok := canonicalUUID(raw); ok {
		return "session-" + id, true
	}
	id, err := uuid.Parse(strings.TrimPrefix(raw, "session-"))
	if err != nil || id == uuid.Nil || raw != "session-"+id.String() {
		return "", false
	}
	return raw, true
}

func identityFrom(agent, source, raw string) (sessionIdentity, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return sessionIdentity{}, invalid
	}
	id := sessionIdentity{Agent: agent, Source: source, Raw: raw}
	switch agent {
	case "dsh":
		label, ok := dshLabel(raw)
		if !ok {
			return sessionIdentity{}, invalid
		}
		id.Raw = label
		id.Native = "dsh:" + label
	case "codex":
		native, ok := canonicalUUID(raw)
		if !ok {
			return sessionIdentity{}, invalid
		}
		id.Native = native
	case "agy":
		id.Native = mappedNative("agy", raw)
	default:
		if strings.HasPrefix(raw, "dsh:") || strings.HasPrefix(raw, "session-") {
			return identityFrom("dsh", source, raw)
		}
		if native, ok := canonicalUUID(raw); ok {
			// Keep existing Codex UUID sessions reachable through --session
			// and WITCHUP_SESSION_ID.
			id.Agent = "codex"
			id.Native = native
			return id, nil
		}
		id.Agent = "generic"
		id.Native = mappedNative("generic", raw)
	}
	return id, nil
}

func takeSessionFlag(args []string) (string, []string, error) {
	out := make([]string, 0, len(args))
	var session string
	for i := 0; i < len(args); i++ {
		if args[i] != "--session" {
			out = append(out, args[i])
			continue
		}
		if i+1 >= len(args) || args[i+1] == "" || strings.HasPrefix(args[i+1], "-") || session != "" {
			return "", nil, invalid
		}
		session = args[i+1]
		i++
	}
	return session, out, nil
}

func firstEnv(getenv func(string) string, names ...string) (string, string) {
	for _, name := range names {
		if value := strings.TrimSpace(getenv(name)); value != "" {
			return name, value
		}
	}
	return "", ""
}

func resolveSession(args []string, getenv func(string) string) (sessionIdentity, []string, error) {
	flag, rest, err := takeSessionFlag(args)
	if err != nil {
		return sessionIdentity{}, nil, err
	}
	if flag != "" {
		id, err := identityFrom("generic", "--session", flag)
		return id, rest, err
	}
	if source, raw := firstEnv(getenv, "WITCHUP_SESSION_ID"); raw != "" {
		id, err := identityFrom("generic", source, raw)
		return id, rest, err
	}
	if source, raw := firstEnv(getenv, "CODEX_THREAD_ID"); raw != "" {
		id, err := identityFrom("codex", source, raw)
		return id, rest, err
	}
	if source, raw := firstEnv(getenv, "ANTIGRAVITY_CONVERSATION_ID"); raw != "" {
		id, err := identityFrom("agy", source, raw)
		return id, rest, err
	}
	// DSH stays on the dedicated `dsh` subcommand and resolveDSHSession.
	return sessionIdentity{}, rest, nil
}

func sessionlessCommand(args []string) bool {
	if len(args) == 0 {
		return false
	}
	switch args[0] {
	case "desktop":
		return true
	case "idea-draft", "doctor":
		return len(args) == 1
	case "skill":
		return len(args) == 2 || len(args) == 3
	default:
		return false
	}
}

func selectDSHSession(flag string, getenv func(string) string) (string, error) {
	if flag != "" {
		label, ok := dshLabel(flag)
		if !ok {
			return "", invalid
		}
		return label, nil
	}
	label, _, err := resolveDSHSession(nil, getenv)
	return label, err
}

func resolveDSHSession(args []string, getenv func(string) string) (string, []string, error) {
	flag, rest, err := takeSessionFlag(args)
	if err != nil {
		return "", nil, err
	}
	if flag != "" {
		label, ok := dshLabel(flag)
		if !ok {
			return "", nil, invalid
		}
		return label, rest, nil
	}
	if _, raw := firstEnv(getenv, "WITCHUP_SESSION_ID"); raw != "" && (strings.HasPrefix(raw, "dsh:") || strings.HasPrefix(raw, "session-")) {
		if label, ok := dshLabel(raw); ok {
			return label, rest, nil
		}
	}
	if _, raw := firstEnv(getenv, "WITCHUP_DSH_SESSION", "DSH_SESSION_ID"); raw != "" {
		label, ok := dshLabel(raw)
		if !ok {
			return "", nil, invalid
		}
		return label, rest, nil
	}
	return "", rest, nil
}

func currentIdentity(native string) sessionIdentity {
	if activeSession.Native != "" && activeSession.Native == native {
		return activeSession
	}
	id := sessionIdentity{Source: "native", Raw: native, Native: native}
	switch {
	case strings.HasPrefix(native, "dsh:"):
		id.Agent = "dsh"
	case canonicalUUIDValid(native):
		id.Agent = "codex"
	default:
		id.Agent = "generic"
	}
	return id
}

func canonicalUUIDValid(raw string) bool {
	_, ok := canonicalUUID(raw)
	return ok
}

func missingSession() error {
	return errors.New("set a session identity with --session, WITCHUP_SESSION_ID, or a supported agent session variable, then supply a command")
}
