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
	if err != nil || id.Native != "" || id.Agent != "" {
		t.Fatalf("ordinary resolveSession consumed DSH env: %+v %v", id, err)
	}
}

func TestSessionNativeMapping(t *testing.T) {
	cases := []struct {
		raw, source, native string
	}{
		{"cursor-session-1", "--session", "fc7db7e6-a4d8-5e7e-8213-7bc02b5331ec"},
		{"cursor-session-1", "WITCHUP_SESSION_ID", "fc7db7e6-a4d8-5e7e-8213-7bc02b5331ec"},
		{"cursor-session-1", "ANTIGRAVITY_CONVERSATION_ID", "6a9e23c4-a488-509c-b197-a55bbebf6382"},
		{"12345678-1234-4234-8234-123456789abc", "CODEX_THREAD_ID", "12345678-1234-4234-8234-123456789abc"},
		{"12345678-1234-4234-8234-123456789abc", "ANTIGRAVITY_CONVERSATION_ID", "7069a61a-f397-574d-9185-b4484dade5b7"},
	}
	for _, c := range cases {
		var id sessionIdentity
		var err error
		switch c.source {
		case "--session":
			id, _, err = resolveSession([]string{"--session", c.raw, "status"}, envMap(nil))
		case "WITCHUP_SESSION_ID":
			id, _, err = resolveSession([]string{"status"}, envMap(map[string]string{"WITCHUP_SESSION_ID": c.raw}))
		case "CODEX_THREAD_ID":
			id, _, err = resolveSession([]string{"status"}, envMap(map[string]string{"CODEX_THREAD_ID": c.raw}))
		case "ANTIGRAVITY_CONVERSATION_ID":
			id, _, err = resolveSession([]string{"status"}, envMap(map[string]string{"ANTIGRAVITY_CONVERSATION_ID": c.raw}))
		}
		if err != nil || id.Native != c.native {
			t.Fatalf("%s %s: %+v %v", c.source, c.raw, id, err)
		}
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
	hubSession := uuid.NewString()
	var buf bytes.Buffer
	if err := writeStatus(&buf, currentIdentity(id.Native), map[string]any{"session_id": hubSession, "device_id": uuid.NewString()}, "authorized"); err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if json.Unmarshal(buf.Bytes(), &out) != nil || out["agent"] != "agy" || out["session_source"] != "ANTIGRAVITY_CONVERSATION_ID" || out["authorization"] != "authorized" || out["native_id"] != id.Native || out["session_id"] != hubSession || out["agent_session_id"] != id.Raw {
		t.Fatalf("status identity: %s", buf.Bytes())
	}
}

func TestMissingSessionMessage(t *testing.T) {
	t.Setenv("DSH_SESSION_ID", "session-"+uuid.NewString())
	t.Setenv("WITCHUP_DSH_SESSION", "")
	t.Setenv("WITCHUP_SESSION_ID", "")
	t.Setenv("CODEX_THREAD_ID", "")
	t.Setenv("ANTIGRAVITY_CONVERSATION_ID", "")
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
	got, err = selectDSHSession(label, envMap(map[string]string{"DSH_SESSION_ID": "not-a-session"}))
	if err != nil || got != label {
		t.Fatalf("valid --session lost to invalid DSH env: %s %v", got, err)
	}
	if _, err = selectDSHSession("", envMap(map[string]string{"DSH_SESSION_ID": "not-a-session"})); err == nil {
		t.Fatal("accepted invalid DSH env without --session")
	}
}

func TestSessionlessCommandsIgnoreDSHEnv(t *testing.T) {
	label := "session-" + uuid.NewString()
	t.Setenv("DSH_SESSION_ID", label)
	t.Setenv("WITCHUP_DSH_SESSION", label)
	t.Setenv("WITCHUP_SESSION_ID", "")
	t.Setenv("CODEX_THREAD_ID", "")
	t.Setenv("ANTIGRAVITY_CONVERSATION_ID", "")
	dir := t.TempDir()
	var doctor bytes.Buffer
	if err := run([]string{"doctor"}, dir, "", nil, &doctor); err != nil {
		t.Fatalf("doctor: %v", err)
	}
	var skill bytes.Buffer
	if err := run([]string{"skill", "list"}, dir, "", nil, &skill); err != nil {
		t.Fatalf("skill list: %v", err)
	}
	raw := `{"messages":[{"id":"a","role":"user","text":"网站先用静态页"}],"topics":[{"title":"网站","items":[{"message":"a","kind":"motivation","quote":"网站先用静态页"}]}]}`
	var draft bytes.Buffer
	if err := run([]string{"idea-draft"}, dir, "", strings.NewReader(raw), &draft); err != nil {
		t.Fatalf("idea-draft: %v", err)
	}
}

func TestDSHFlagOverridesInvalidEnv(t *testing.T) {
	label := "session-" + uuid.NewString()
	t.Setenv("DSH_SESSION_ID", "not-a-session")
	t.Setenv("WITCHUP_DSH_SESSION", "also-invalid")
	t.Setenv("WITCHUP_SESSION_ID", "")
	activeSession = sessionIdentity{}
	defer func() { activeSession = sessionIdentity{} }()
	err := run([]string{"--session", label, "dsh", uuid.NewString(), "status"}, t.TempDir(), "", nil, &bytes.Buffer{})
	if err == nil {
		t.Fatal("missing DSH profile succeeded")
	}
	if activeSession.Raw != label || activeSession.Native != "dsh:"+label {
		t.Fatalf("invalid env blocked --session: active=%+v err=%v", activeSession, err)
	}
}
