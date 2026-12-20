package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/zxy920319/witchup/internal/remote"
	"golang.org/x/sys/windows"
)

// A fresh standalone DSH with a test-only Cordis extension. Never load a
// user's profile, inject into an existing process, or use a Desktop lease.
// The extension sees only the new ID. No prompt/event stream or grant.
const nativeStatus = `
import {execFileSync} from "node:child_process"
import {writeFileSync,existsSync} from "node:fs"
export const name = "fixture-status"
export function apply(ctx) {
  let used = false
  ctx.on("session/created", ({id}) => {
    if (used || !/^session-[a-f0-9-]{36}$/.test(id)) return
    used = true
    writeFileSync("identity", id, {flag:"wx"})
    const cell = new Int32Array(new SharedArrayBuffer(4))
    const until = Date.now()+15000
    for (const step of ["authorized","revoked"]) {
      while(!existsSync(step)) {
        if (Date.now()>=until) return
        Atomics.wait(cell,0,0,20)
      }
      let result = "denied"
      try {
        const response = JSON.parse(execFileSync(process.env.TEST_CLIENT,["dsh",process.env.TEST_PROJECT,"status"],{
          windowsHide:true, shell:false, timeout:5000, maxBuffer:65536, stdio:["ignore","pipe","pipe"],
          env:{SystemRoot:process.env.SystemRoot,APPDATA:process.env.TEST_APPDATA,WITCHUP_DSH_SESSION:id}
        }))
        result = response.session_id
      } catch (e) { if(e.status!==1) result="failed" }
      writeFileSync(step+".result",result,{flag:"wx"})
    }
  })
}
`

func testNativeDSH(t *testing.T, ctx context.Context, dir, exe, origin, cert string, project uuid.UUID, stdin io.Writer, reader *bufio.Reader) {
	t.Helper()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	guard := os.Getenv("WITCHUP_TEST_PIN_GUARD")
	if !filepath.IsAbs(guard) || filepath.Base(guard) != "dsh_pin.exe" {
		t.Fatal("DSH pin guard required")
	}
	pin := exec.CommandContext(ctx, guard)
	release, e := pin.StdinPipe()
	must(e)
	defer release.Close()
	ack, e := pin.StdoutPipe()
	must(e)
	must(pin.Start())
	defer func() { fmt.Fprintln(release, "done"); must(pin.Wait()) }()
	msg, e := bufio.NewReader(ack).ReadString('\n')
	must(e)
	if strings.TrimSpace(msg) != "pinned" {
		t.Fatal("unreviewed DSH")
	}
	home, e := windows.KnownFolderPath(windows.FOLDERID_Profile, 0)
	must(e)
	root := filepath.Join(home, "AppData", "Local", "Programs", "DeepSeek Harness")
	entry := filepath.Join(root, "resources", "app.asar", "dsh", "node_modules", "@deepseek-ai", "dsh-desktop-host", "lib", "cli.js")
	tmp := filepath.Join(dir, "independent")
	cli := filepath.Join(tmp, "cli")
	profileDir := filepath.Join(cli, "profiles", "headless")
	work := filepath.Join(tmp, "work")
	app := filepath.Join(tmp, "client")
	for _, p := range []string{profileDir, work, app} {
		must(os.MkdirAll(p, 0700))
	}
	// Block any model turn. The only expected success is Client status.
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(401) }))
	defer stub.Close()
	plugin := filepath.Join(profileDir, "fixture.mjs")
	yaml := fmt.Sprintf("- insert:\n    - id: fixture-status\n      name: '%s'\n- id: llm-deepseek\n  config:\n    baseURL: '%s/anthropic'\n", strings.ReplaceAll(filepath.ToSlash(plugin), "'", "''"), stub.URL)
	for _, name := range strings.Fields("typert-gateway remote-access tool-plugin-manager tool-bash tool-pwsh tool-jobs tool-fs tool-fs-search tool-skill tool-agent-team tool-subagent-control tool-subagent tool-subagent-fork tool-workflow tool-todo tool-goal tool-web agent-instructions skill-filesystem upstream-skills web-search-deepseek web-deepseek-api web-fetch-http mcp-resources session-telemetry-otel session-title-llm") {
		yaml += "- id: " + name + "\n  disabled: true\n"
	}
	overlay := filepath.Join(profileDir, "cordis.patch.yml")
	must(os.WriteFile(plugin, []byte(nativeStatus), 0600))
	must(os.WriteFile(overlay, []byte(yaml), 0600))
	for _, path := range []string{exe, plugin, overlay} {
		ptr, e := windows.UTF16PtrFromString(path)
		must(e)
		h, e := windows.CreateFile(ptr, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, 0, 0)
		must(e)
		defer windows.CloseHandle(h)
	}
	run, cancel := context.WithTimeout(ctx, 35*time.Second)
	defer cancel()
	cmd := exec.CommandContext(run, filepath.Join(root, "DeepSeek Harness.exe"), "--expose-internals", entry, "headless", "--json", "--permission-mode", "read-only", "--approval-policy", "ask", "-")
	sys := os.Getenv("SystemRoot")
	cmd.Env = []string{"SystemRoot=" + sys, "WINDIR=" + sys, "PATH=" + filepath.Join(sys, "System32"), "USERPROFILE=" + tmp, "APPDATA=" + tmp, "LOCALAPPDATA=" + tmp, "TEMP=" + tmp, "TMP=" + tmp, "DSH_HOME=" + cli, "ELECTRON_RUN_AS_NODE=1", "DEEPSEEK_BASE_URL=" + stub.URL + "/anthropic", "TEST_PROJECT=" + project.String(), "TEST_CLIENT=" + exe, "TEST_APPDATA=" + app}
	cmd.Dir = work
	cmd.Stdin = strings.NewReader("Local status fixture only.\n")
	must(cmd.Start())
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	read := func(name string) string {
		t.Helper()
		for {
			if b, e := os.ReadFile(filepath.Join(work, name)); e == nil && len(b) > 0 {
				return string(b)
			}
			select {
			case err := <-done:
				t.Fatalf("DSH stopped before %s (%v)", name, err)
			case <-time.After(25 * time.Millisecond):
			}
		}
	}
	label := read("identity")
	id, e := uuid.Parse(strings.TrimPrefix(label, "session-"))
	if e != nil || id == uuid.Nil || label != "session-"+id.String() {
		t.Fatal("bad native id")
	}
	fmt.Fprintln(stdin, "native-dsh", label)
	var grant struct {
		Label, Key string
		Session    uuid.UUID
	}
	line, e := reader.ReadBytes('\n')
	must(e)
	must(json.Unmarshal(line, &grant))
	if grant.Label != label || grant.Session == uuid.Nil {
		t.Fatal("wrong session")
	}
	login := exec.CommandContext(ctx, exe, "dsh", project.String(), "login", origin, cert)
	login.Env = []string{"SystemRoot=" + sys, "APPDATA=" + app, "WITCHUP_DSH_SESSION=" + label}
	login.Stdin = strings.NewReader(grant.Key)
	b, e := login.Output()
	must(e)
	var resp remote.Response
	if json.Unmarshal(b, &resp) != nil || resp.Session != grant.Session || resp.CodexDevice || bytes.Contains(b, []byte(grant.Key)) {
		t.Fatal("invalid binding")
	}
	must(os.WriteFile(filepath.Join(work, "authorized"), nil, 0600))
	if read("authorized.result") != grant.Session.String() {
		t.Fatal("native Client status")
	}
	fmt.Fprintln(stdin, "revoke-dsh")
	reply, e := reader.ReadString('\n')
	must(e)
	if strings.TrimSpace(reply) != "revoked" {
		t.Fatal("missing revoke")
	}
	must(os.WriteFile(filepath.Join(work, "revoked"), nil, 0600))
	if read("revoked.result") != "denied" {
		t.Fatal("native Client revocation")
	}
	if err := <-done; run.Err() != nil || err == nil {
		t.Fatal("expected unavailable model")
	}
	fmt.Fprintln(stdin, "native-finished")
	reply, e = reader.ReadString('\n')
	must(e)
	if strings.TrimSpace(reply) != "verified" {
		t.Fatal("native status counts")
	}
	t.Log("Independent signed DSH: fresh native ID, Client login + status HTTP 200, revoked status HTTP 401/403, model unavailable")
}
