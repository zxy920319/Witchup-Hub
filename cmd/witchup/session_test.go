package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func envMap(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestResolveSessionPriority(t *testing.T) {
	codex := uuid.NewString()
	agy := uuid.NewString()
	dsh := "session-" + uuid.NewString()
	getenv := envMap(map[string]string{
		"WITCHUP_SESSION_ID":          "explicit-session",
		"CODEX_THREAD_ID":             codex,
		"ANTIGRAVITY_CONVERSATION_ID": agy,
		"WITCHUP_DSH_SESSION":         dsh,
		"DSH_SESSION_ID":              "session-" + uuid.NewString(),
	})
	id, args, err := resolveSession([]string{"--session", "flag-session", "status"}, getenv)
	if err != nil || id.Source != "--session" || id.Raw != "flag-session" || strings.Join(args, " ") != "status" {
		t.Fatalf("flag: %+v %v %v", id, args, err)
	}
	id, _, err = resolveSession([]string{"status"}, getenv)
	if err != nil || id.Source != "WITCHUP_SESSION_ID" || id.Raw != "explicit-session" {
		t.Fatalf("witchup session: %+v %v", id, err)
	}
	getenv = envMap(map[string]string{
		"CODEX_THREAD_ID":             codex,
		"ANTIGRAVITY_CONVERSATION_ID": agy,
		"WITCHUP_DSH_SESSION":         dsh,
	})
	id, _, err = resolveSession([]string{"status"}, getenv)
	if err != nil || id.Agent != "codex" || id.Native != codex || id.Source != "CODEX_THREAD_ID" {
		t.Fatalf("codex: %+v %v", id, err)
	}
	getenv = envMap(map[string]string{
		"ANTIGRAVITY_CONVERSATION_ID": agy,
		"WITCHUP_DSH_SESSION":         dsh,
	})
	id, _, err = resolveSession([]string{"status"}, getenv)
	if err != nil || id.Agent != "agy" || id.Raw != agy || id.Native == agy || id.Native == codex {
		t.Fatalf("agy: %+v %v", id, err)
	}
	getenv = envMap(map[string]string{"WITCHUP_DSH_SESSION": dsh, "DSH_SESSION_ID": "session-" + uuid.NewString()})
	id, _, err = resolveSession([]string{"status"}, getenv)
	if err != nil || id.Agent != "dsh" || id.Native != "dsh:"+dsh || id.Source != "WITCHUP_DSH_SESSION" {
		t.Fatalf("dsh: %+v %v", id, err)
	}
}

func TestResolveSessionCompatibilityAndIsolation(t *testing.T) {
	codex := uuid.NewString()
	id, err := identityFrom("generic", "--session", codex)
	if err != nil || id.Agent != "codex" || id.Native != codex {
		t.Fatalf("codex uuid compatibility: %+v %v", id, err)
	}
	agy, err := identityFrom("agy", "ANTIGRAVITY_CONVERSATION_ID", codex)
	if err != nil || agy.Native == codex || agy.Native != mappedNative("agy", codex) {
		t.Fatalf("agy isolation: %+v %v", agy, err)
	}
	other, err := identityFrom("agy", "ANTIGRAVITY_CONVERSATION_ID", uuid.NewString())
	if err != nil || other.Native == agy.Native {
		t.Fatal("agy sessions collided")
	}
	generic, err := identityFrom("generic", "WITCHUP_SESSION_ID", "cursor-session-1")
	again, err2 := identityFrom("generic", "--session", "cursor-session-1")
	if err != nil || err2 != nil || generic.Native != again.Native || generic.Native == "cursor-session-1" || !canonicalUUIDValid(generic.Native) {
		t.Fatalf("generic mapping: %+v %+v %v %v", generic, again, err, err2)
	}
	label := "session-" + uuid.NewString()
	dsh, err := identityFrom("dsh", "WITCHUP_DSH_SESSION", "dsh:"+label)
	if err != nil || dsh.Native != "dsh:"+label {
		t.Fatalf("dsh prefix: %+v %v", dsh, err)
	}
	if _, err := identityFrom("codex", "CODEX_THREAD_ID", "not-a-uuid"); err == nil {
		t.Fatal("accepted non-uuid codex identity")
	}
	first, _, err := resolveSession([]string{"status"}, envMap(nil))
	second, _, err2 := resolveSession([]string{"status"}, envMap(nil))
	if err != nil || err2 != nil || first.Native != "" || second.Native != "" {
		t.Fatal("generated a random identity")
	}
}

func TestSessionFlagDoesNotBypassProfile(t *testing.T) {
	dir := t.TempDir()
	native := uuid.NewString()
	id, args, err := resolveSession([]string{"--session", native, "status"}, envMap(nil))
	if err != nil || id.Native != native {
		t.Fatal(err)
	}
	activeSession = id
	defer func() { activeSession = sessionIdentity{} }()
	if err := run(args, dir, id.Native, bytes.NewReader(nil), &bytes.Buffer{}); err == nil {
		t.Fatal("session flag bypassed missing device authorization")
	}
	if _, err := os.Stat(filepath.Join(dir, "Witchup", "codex-device.dpapi")); !os.IsNotExist(err) {
		t.Fatal("created a device credential")
	}
}

func TestStatusReportsSessionIdentity(t *testing.T) {
	id, err := identityFrom("agy", "ANTIGRAVITY_CONVERSATION_ID", uuid.NewString())
	if err != nil {
		t.Fatal(err)
	}
	activeSession = id
	defer func() { activeSession = sessionIdentity{} }()
	var buf bytes.Buffer
	if err := writeStatus(&buf, currentIdentity(id.Native), map[string]any{"session_id": uuid.NewString(), "device_id": uuid.NewString()}, "authorized"); err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if json.Unmarshal(buf.Bytes(), &out) != nil || out["agent"] != "agy" || out["session_source"] != "ANTIGRAVITY_CONVERSATION_ID" || out["authorization"] != "authorized" || out["native_id"] != id.Native {
		t.Fatalf("status identity: %s", buf.Bytes())
	}
}

func TestMissingSessionMessage(t *testing.T) {
	err := run([]string{"status"}, t.TempDir(), "", nil, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "session identity") || strings.Contains(err.Error(), "CODEX_THREAD_ID") {
		t.Fatalf("message: %v", err)
	}
}

func TestDSHSessionResolution(t *testing.T) {
	label := "session-" + uuid.NewString()
	got, args, err := resolveDSHSession([]string{"--session", "dsh:" + label, "proj", "status"}, envMap(map[string]string{"CODEX_THREAD_ID": uuid.NewString()}))
	if err != nil || got != label || strings.Join(args, " ") != "proj status" {
		t.Fatalf("dsh flag: %s %v %v", got, args, err)
	}
	got, _, err = resolveDSHSession([]string{"proj", "status"}, envMap(map[string]string{"DSH_SESSION_ID": label, "CODEX_THREAD_ID": uuid.NewString()}))
	if err != nil || got != label {
		t.Fatalf("dsh env: %s %v", got, err)
	}
}
