package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/zxy920319/witchup/internal/remote"
)

func remoteHubRoot(t *testing.T) string {
	t.Helper()
	if root := os.Getenv("WITCHUP_TEST_HUB_ROOT"); root != "" {
		if !filepath.IsAbs(root) {
			t.Fatal("WITCHUP_TEST_HUB_ROOT must be an absolute path")
		}
		if _, err := os.Stat(filepath.Join(root, "cmd", "core")); err != nil {
			t.Fatal(err)
		}
		return root
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}

func copyClientExe(t *testing.T, src, dst string) {
	t.Helper()
	if !filepath.IsAbs(src) {
		t.Fatal("WITCHUP_TEST_CLIENT_EXE must be an absolute path")
	}
	in, err := os.Open(src)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		t.Fatal(err)
	}
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}
}

func logExeHash(t *testing.T, path string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	t.Logf("witchup.exe sha256=%s", hex.EncodeToString(sum[:]))
}

func TestRemoteWindows(t *testing.T) {
	if os.Getenv("WITCHUP_TEST_REMOTE") != "1" {
		t.Skip("requires Docker Linux containers")
	}
	ctx, stop := context.WithTimeout(t.Context(), 6*time.Minute)
	defer stop()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	docker := func(args ...string) string {
		t.Helper()
		b, err := exec.CommandContext(ctx, "docker", args...).Output()
		if err != nil {
			t.Fatal("docker", args[0], err)
		}
		return strings.TrimSpace(string(b))
	}
	exe := filepath.Join(dir, "witchup.exe")
	fixture := filepath.Join(dir, "fixture")
	hubRoot := remoteHubRoot(t)
	build := exec.CommandContext(ctx, "go", "test", "-c", "-o", fixture, "./cmd/core")
	build.Dir = hubRoot
	build.Env = append(os.Environ(), "GOOS=linux", "CGO_ENABLED=0", "GOARCH=amd64")
	build.Stderr = os.Stderr
	must(build.Run())
	if clientExe := os.Getenv("WITCHUP_TEST_CLIENT_EXE"); clientExe != "" {
		copyClientExe(t, clientExe, exe)
	} else {
		must(exec.CommandContext(ctx, "go", "build", "-o", exe, ".").Run())
	}
	logExeHash(t, exe)
	container := docker("run", "--rm", "--label", "witchup.product=hub", "--label", "witchup.purpose=remote-test", "--label", "witchup.temporary=true", "--label", "witchup.run="+uuid.NewString(), "-d", "-p", "127.0.0.1::8443", "-e", "POSTGRES_HOST_AUTH_METHOD=trust", "postgres:17-alpine", "-c", "listen_addresses=")
	defer func() { must(exec.Command("docker", "stop", "-t", "2", container).Run()) }()
	docker("cp", fixture, container+":/tmp/fixture")
	docker("exec", container, "chmod", "755", "/tmp/fixture")
	origin := "https://" + docker("port", container, "8443/tcp")
	for i := 0; i < 60; i++ {
		if exec.CommandContext(ctx, "docker", "exec", container, "sh", "-c", "test -f /var/lib/postgresql/data/postmaster.pid && test $(head -1 /var/lib/postgresql/data/postmaster.pid) = 1 && pg_isready -U postgres").Run() == nil {
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	native := uuid.NewString()
	server := exec.CommandContext(ctx, "docker", "exec", "-i", "-u", "postgres", "-e", "WITCHUP_TEST_REMOTE_ORIGIN="+origin, "-e", "TEST_NATIVE="+native, "-e", "TEST_DIR="+dir, container, "/tmp/fixture", "-test.run=^TestRemoteFixture$", "-test.timeout=5m")
	stdin, err := server.StdinPipe()
	must(err)
	defer stdin.Close()
	stdout, err := server.StdoutPipe()
	must(err)
	must(server.Start())
	reader := bufio.NewReader(stdout)
	line, err := reader.ReadBytes('\n')
	must(err)
	var data struct {
		Doc, Project, Ticket, Race uuid.UUID
		Peer                       string
		Token                      string
		Cert                       []byte
	}
	if json.Unmarshal(line, &data) != nil || data.Token == "" {
		t.Fatal("fixture setup failed", strings.HasPrefix(string(line), "--- FAIL"))
	}
	cert := filepath.Join(dir, "test.pem")
	must(os.WriteFile(cert, data.Cert, 0600))
	call := func(input string, want string, args ...string) remote.Response {
		t.Helper()
		cmd := exec.CommandContext(ctx, exe, args...)
		cmd.Env = append(os.Environ(), "APPDATA="+dir, "CODEX_THREAD_ID="+native)
		cmd.Stdin = strings.NewReader(input)
		b, err := cmd.CombinedOutput()
		if bytes.Contains(b, []byte(data.Token)) {
			t.Fatal("credential printed")
		}
		if (err == nil) != (want == "") || !strings.Contains(string(b), want) {
			t.Fatalf("%s expected %q got %s", args[0], want, b)
		}
		var res remote.Response
		if len(args) == 2 && args[1] == "--check-size" {
			var sizes map[string]int64
			must(json.Unmarshal(b, &sizes))
			if sizes["request_bytes"] <= 4096 || sizes["request_bytes"]+sizes["remaining_bytes"] != remote.RequestLimit("complete") || sizes["limit_bytes"] != remote.RequestLimit("complete") {
				t.Fatal("wrong size preview")
			}
			return res
		}
		if args[0] == "doctor" {
			var d diagnostics
			must(json.Unmarshal(b, &d))
			if d.Grant != "verified" {
				t.Fatal("remote credential not verified")
			}
			return res
		}
		if args[0] != "config" && err == nil {
			must(json.Unmarshal(b, &res))
		}
		return res
	}
	call("", "", "config", origin, data.Project.String(), cert)
	login := call(data.Token, "", "login")
	if !login.CodexDevice {
		t.Fatal("device grant not reported")
	}
	if os.Getenv("WITCHUP_TEST_NATIVE_DSH") == "1" {
		testNativeDSH(t, ctx, dir, exe, origin, cert, data.Project, stdin, reader)
		if call("", "", "status").Session != login.Session {
			t.Fatal("peer changed")
		}
		fmt.Fprintln(stdin, "done")
		must(server.Wait())
		return
	}
	if os.Getenv("WITCHUP_TEST_DSH") == "1" {
		fmt.Fprintln(stdin, "dsh")
		var fixture struct {
			Label, Key, Other string
			Session           uuid.UUID
		}
		b, e := reader.ReadBytes('\n')
		must(e)
		must(json.Unmarshal(b, &fixture))
		if fixture.Key == "" || fixture.Other == "" || fixture.Session == uuid.Nil {
			t.Fatal("invalid DSH fixture")
		}
		runDSH := func(label, project, input string, accept bool, args ...string) remote.Response {
			t.Helper()
			cmd := exec.CommandContext(ctx, exe, append([]string{"dsh", project}, args...)...)
			cmd.Env = append(os.Environ(), "APPDATA="+dir, "CODEX_THREAD_ID=", "WITCHUP_DSH_SESSION="+label)
			cmd.Stdin = strings.NewReader(input)
			b, e := cmd.CombinedOutput()
			if (e == nil) != accept || bytes.Contains(b, []byte(fixture.Key)) || bytes.Contains(b, []byte(fixture.Other)) || bytes.Contains(b, []byte(data.Token)) {
				t.Fatal("unexpected DSH result", args[0], accept)
			}
			var v remote.Response
			if accept {
				must(json.Unmarshal(b, &v))
				if v.Session != fixture.Session || v.CodexDevice {
					t.Fatal("identity mismatch")
				}
			}
			return v
		}
		project, label := data.Project.String(), fixture.Label
		runDSH(label, project, "", false, "status")
		runDSH(label, project, data.Token, false, "login", origin, cert)
		runDSH(label, project, fixture.Other, false, "login", origin, cert)
		runDSH("session-"+uuid.NewString(), project, fixture.Key, false, "login", origin, cert)
		runDSH(label, project, fixture.Key, true, "login", origin, cert)
		runDSH(label, project, fixture.Key, false, "login", origin, cert)
		runDSH("", project, "", false, "status")
		runDSH(label, uuid.NewString(), "", false, "status")
		runDSH(label, project, "", true, "status")
		frame := func(v any) string { b, e := json.Marshal(v); must(e); return string(b) }
		args := map[string]any{"ticket_id": data.Ticket}
		v := runDSH(label, project, frame(args), true, "context")
		args["row_version"], args["snapshot_id"], args["request_id"] = v.Version, v.Snapshot, uuid.New()
		v = runDSH(label, project, frame(args), true, "claim")
		args["row_version"], args["workspace_report"], args["request_id"] = v.Version, map[string]string{"mode": "isolated"}, uuid.New()
		v = runDSH(label, project, frame(args), true, "start")
		if v.Execution == nil {
			t.Fatal("missing DSH execution")
		}
		runDSH(label, project, frame(map[string]any{"ticket_id": data.Ticket, "row_version": v.Version, "snapshot_id": v.Snapshot, "execution_id": v.Execution, "request_id": uuid.New(), "summary": "denied"}), false, "report")
		fmt.Fprintln(stdin, "revoke-dsh")
		reply, e := reader.ReadString('\n')
		must(e)
		if strings.TrimSpace(reply) != "revoked" {
			t.Fatal("revoke DSH")
		}
		runDSH(label, project, "", false, "status")
		if call("", "", "status").Session != login.Session {
			t.Fatal("peer changed")
		}
		fmt.Fprintln(stdin, "done")
		must(server.Wait())
		t.Log("Dedicated DSH session: independent login, context, claim, start, wrong provider, grant limits, revocation, Codex peer retained")
		return
	}
	if link := os.Getenv("WITCHUP_TEST_DESKTOP"); link != "" {
		testDesktop(t, ctx, link, dir, exe, origin, cert, native, data.Project, data.Ticket, stdin, reader, call)
		must(server.Wait())
		return
	}
	initial := native
	second := uuid.NewString()
	native = second
	another := call("", "", "status")
	if another.Session == login.Session || another.Device != login.Device || call("", "", "status").Session != another.Session {
		t.Fatal("independent stable thread expected")
	}
	call("", "", "doctor")
	native = initial
	session := profile{Origin: origin, Native: native, Roots: data.Cert, Token: data.Token, Project: data.Project}
	other := session
	other.Token = data.Peer
	peer := secondClient(t, ctx, other)
	raceClaims(t, session.call, peer, data.Race)
	binding, err := session.call("resume-check", remote.Request{})
	must(err)
	if binding.Busy || binding.Session != login.Session || binding.Device != login.Device || binding.LocalPath != dir || binding.Provider != "codex" {
		t.Fatal("wrong resume binding")
	}
	call("", "", "doctor")
	_, err = fmt.Fprintln(stdin, binding.Session)
	must(err)
	rawLink, err := reader.ReadBytes('\n')
	must(err)
	var issued string
	must(json.Unmarshal(rawLink, &issued))
	testLauncher(t, ctx, dir, exe, native, issued, data.Project, binding.Device, binding.Session)
	if call("", "", "status").Session != login.Session {
		t.Fatal("session changed")
	}
	files, err := filepath.Glob(filepath.Join(dir, "Witchup", "*.dpapi"))
	must(err)
	if len(files) != 1 {
		t.Fatal("unexpected profile files")
	}
	sealed, err := os.ReadFile(files[0])
	must(err)
	if bytes.Contains(sealed, []byte(data.Token)) {
		t.Fatal("plaintext token")
	}
	if !bytes.Contains(call("", "", "status").Context, []byte("idea_pocket")) {
		t.Fatal("missing Idea capability")
	}
	ideaID := uuid.New()
	ideaCall := func(kind string, key uuid.UUID, v int64, raw, want string) remote.Response {
		b, e := json.Marshal(remote.Request{Kind: kind, Object: ideaID, Key: key, Version: v, Task: json.RawMessage(raw)})
		must(e)
		return call(string(b), want, "manage")
	}
	capture := uuid.New()
	ideaCall("idea_write", capture, 0, `{"original":"Continue tomorrow"}`, "HTTPS connection failed")
	if !bytes.Contains(ideaCall("idea_history", uuid.Nil, 0, "{}", "").Context, []byte(capture.String())) {
		t.Fatal("missing committed request")
	}
	for range 2 {
		if ideaCall("idea_write", capture, 0, `{"original":"Continue tomorrow"}`, "").Version != 1 {
			t.Fatal("replay")
		}
	}
	ideaCall("idea_write", uuid.New(), 1, `{"status":"Active","note":{"section":"resume","kind":"thought","attribution":"user","text":"Next step","source":"meeting"}}`, "")
	ideaCall("idea_write", uuid.New(), 1, `{"status":"Archived"}`, "current idea version 2")
	fileID, versionID := uuid.New(), uuid.New()
	fileCall := func(kind, want string) remote.Response {
		b, e := json.Marshal(remote.Request{Kind: kind, Object: fileID, Key: uuid.New(), Task: json.RawMessage(`{"name":"proof.txt","version_id":"` + versionID.String() + `","data":"cHJvb2Y="}`)})
		must(e)
		return call(string(b), want, "files")
	}
	fileCall("put", "")
	if !bytes.Contains(fileCall("get", "").Context, []byte("cHJvb2Y=")) {
		t.Fatal("file read")
	}
	ideaCall("idea_write", uuid.New(), 2, `{"link":{"kind":"project","target":"`+data.Project.String()+`"}}`, "")
	for _, kind := range []string{"idea_get", "idea_brief", "idea_links", "idea_history", "idea_search", "idea_export"} {
		out := ideaCall(kind, uuid.Nil, 0, "{}", "")
		if len(out.Context) < 3 || kind == "idea_export" && !bytes.Contains(out.Context, []byte("Next step")) {
			t.Fatal(kind)
		}
	}
	{
		trace := func(in remote.Request, want string) string {
			b, e := json.Marshal(in)
			must(e)
			return string(call(string(b), want, "manage").Context)
		}
		lookup := func(from string, id uuid.UUID, history bool) string {
			task, _ := json.Marshal(map[string]any{"from": from, "history": history})
			return trace(remote.Request{Kind: "idea_sources", Object: id, Task: task}, "")
		}
		if !strings.Contains(lookup("ticket", data.Ticket, false), "unknown") {
			t.Fatal("legacy provenance")
		}
		traceID := uuid.New()
		input := map[string]any{"idea_id": ideaID, "session_id": login.Session, "ticket_id": data.Ticket, "spec_id": data.Doc, "spec_revision": 1, "topic": "First topic", "first_message": "m1", "last_message": "m3", "speaker": "mixed", "provider": "test", "availability": "unknown", "relation": "produced"}
		task, _ := json.Marshal(input)
		create := remote.Request{Kind: "idea_trace", Object: traceID, Version: 3, Task: task, Key: uuid.New()}
		for range 2 {
			trace(create, "")
		}
		for from, id := range map[string]uuid.UUID{"source": traceID, "idea": ideaID, "ticket": data.Ticket, "session": login.Session, "spec": data.Doc} {
			if strings.Count(lookup(from, id, false), "First topic") != 1 {
				t.Fatal("reverse lookup", from)
			}
		}
		selected := selection{Idea: ideaID, Trace: traceID, Ticket: &data.Ticket, Content: 3, Topic: "First topic", Message: "m1", Items: []material{{Topic: "First topic", Message: "m1", Description: "workflow", Kind: "mermaid", Text: "flowchart LR\n A-->B"}, {Topic: "other", Message: "m1", Description: "ignore", Text: "unrelated"}}}
		rawExtract, _ := json.Marshal(selected)
		artID := uuid.New()
		extract, _ := json.Marshal(remote.Request{Kind: "extract", Object: artID, Key: uuid.New(), Task: rawExtract})
		for range 2 {
			call(string(extract), "", "files")
		}
		find, _ := json.Marshal(remote.Request{Kind: "artifacts", Object: artID})
		if !bytes.Contains(call(string(find), "", "files").Context, []byte("workflow")) {
			t.Fatal("artifact missing")
		}
		create.Key = uuid.New()
		create.Object = uuid.New()
		trace(create, "409")
		trace(remote.Request{Kind: "idea_untrace", Object: traceID, Version: 3, Key: uuid.New()}, "")
		if string(call(string(find), "", "files").Context) != "[]" {
			t.Fatal("withdrawn artifact")
		}
		if strings.Contains(lookup("idea", ideaID, false), "First topic") || !strings.Contains(lookup("idea", ideaID, true), "removed_at") {
			t.Fatal("unlink audit")
		}
	}
	if trial := os.Getenv("WITCHUP_ARTIFACT_TRIAL"); trial != "" {
		cmd := exec.CommandContext(ctx, "node", "../../scripts/idea-artifact-trial.mjs", exe, trial)
		cmd.Env = append(os.Environ(), "APPDATA="+dir, "CODEX_THREAD_ID="+native)
		childIn, e := cmd.StdinPipe()
		must(e)
		childOut, e := cmd.StdoutPipe()
		must(e)
		cmd.Stderr = os.Stderr
		must(cmd.Start())
		scan := bufio.NewScanner(childOut)
		for scan.Scan() {
			if scan.Text() == "restart fixture" {
				_, e = fmt.Fprintln(stdin, "restart")
				must(e)
				status, e := reader.ReadString('\n')
				must(e)
				if strings.TrimSpace(status) != "ready" {
					t.Fatal("restart failed")
				}
				_, e = fmt.Fprintln(childIn, "ready")
				must(e)
				childIn.Close()
			} else {
				t.Log(scan.Text())
			}
		}
		must(scan.Err())
		must(cmd.Wait())
	}
	if trial := os.Getenv("WITCHUP_IDEA_TRIAL"); trial != "" {
		trialCmd := exec.CommandContext(ctx, "node", "../../scripts/idea-trial.mjs", exe, trial)
		trialCmd.Env = append(os.Environ(), "APPDATA="+dir, "CODEX_THREAD_ID="+native)
		trialCmd.Stdout = os.Stdout
		trialCmd.Stderr = os.Stderr
		must(trialCmd.Run())
	}
	var before int64
	for want := 33; want > 0; {
		req, err := json.Marshal(remote.Request{Object: data.Doc, HistoryPage: "revisions", BeforeRevision: before})
		must(err)
		raw := call(string(req), "", "history").Context
		var page struct {
			Revisions []struct {
				Revision int
				Body     string
			}
			Next int64 `json:"next_before_revision"`
		}
		must(json.Unmarshal(raw, &page))
		if len(raw) > 3<<20 || len(page.Revisions) == 0 || len(page.Revisions) > 2 {
			t.Fatal("unbounded or empty page")
		}
		for _, rev := range page.Revisions {
			if rev.Revision != want || rev.Body != fmt.Sprint(want)+strings.Repeat("x", (1<<20)-len(fmt.Sprint(want))) {
				t.Fatal("incorrect revision", want)
			}
			want--
		}
		if want == 0 && page.Next != 0 || want > 0 && page.Next != int64(want+1) {
			t.Fatal("incorrect continuation")
		}
		if before == 0 {
			// Publish between separate CLI invocations. The next page must still start at 31.
			docker("exec", container, "psql", "-U", "postgres", "-v", "ON_ERROR_STOP=1", "-c", `INSERT INTO document_revisions(workspace_id,project_id,document_id,revision,title,body,body_sha256,actor_id,change_note)
 SELECT workspace_id,project_id,document_id,34,title,body,body_sha256,actor_id,change_note FROM document_revisions WHERE revision=33`)
		}
		before = page.Next
	}
	plan := uuid.New()
	body, err := json.Marshal(remote.Request{Kind: "task", Object: plan, Key: uuid.New(), Task: json.RawMessage(`{"Title":"Isolated CLI plan","Tags":[]}`)})
	must(err)
	if call(string(body), "", "manage").Version != 2 {
		t.Fatal("missing plan receipt")
	}
	body, err = json.Marshal(remote.Request{Object: plan})
	must(err)
	if !bytes.Contains(call(string(body), "", "history").Context, []byte("Isolated CLI plan")) {
		t.Fatal("plan not persisted")
	}
	body, err = json.Marshal(remote.Request{Kind: "calendar", Key: uuid.New()})
	must(err)
	call(string(body), "", "manage")
	series := uuid.New()
	manage := func(kind string, version int64, data any, key uuid.UUID, want string) json.RawMessage {
		t.Helper()
		task, e := json.Marshal(data)
		must(e)
		b, e := json.Marshal(remote.Request{Kind: kind, Object: series, Key: key, Version: version, Task: task})
		must(e)
		return call(string(b), want, "manage").Context
	}
	manage("create_entry", 0, map[string]string{"Kind": "recurring_task", "Title": "First reminder", "Zone": "Europe/London", "Start": "2030-07-12T10:00:00Z", "Recurrence": "FREQ=DAILY;COUNT=3"}, uuid.New(), "")
	window := map[string]any{"From": "2030-07-12", "Days": 3}
	if _, err := peer("manage", remote.Request{Kind: "occurrences", Object: series, Task: json.RawMessage(`{"From":"2030-07-12","Days":3}`)}); err == nil {
		t.Fatal("unprivileged calendar read")
	}
	type slot struct {
		ID            uuid.UUID
		Version       int64 `json:"slot_version"`
		Start, Status string
	}
	readSlots := func() []slot {
		t.Helper()
		var result struct{ Occurrences []slot }
		must(json.Unmarshal(manage("occurrences", 0, window, uuid.New(), ""), &result))
		if len(result.Occurrences) != 3 {
			t.Fatal("missing slots")
		}
		return result.Occurrences
	}
	manage("occurrences", 0, map[string]any{"From": "2030-07-12", "Days": 367}, uuid.New(), "400")
	slots := readSlots()
	first := slots[0]
	if first.ID == uuid.Nil || first.Version != 1 {
		t.Fatal("invalid first slot")
	}
	reminder := map[string]any{"Due": "2030-07-12T08:30:00Z", "Occurrence": first.ID, "SlotVersion": first.Version}
	k := uuid.New()
	a := manage("create_reminder", 1, reminder, k, "")
	if !bytes.Contains(a, []byte("local-preview")) || !bytes.Contains(a, []byte("device_visibility")) || !bytes.Equal(a, manage("create_reminder", 1, reminder, k, "")) {
		t.Fatal("reminder replay")
	}
	move := map[string]any{"Start": "2030-07-12T12:00:00Z", "Occurrence": first.ID, "SlotVersion": first.Version}
	k = uuid.New()
	a = manage("move_occurrence", 1, move, k, "")
	if !bytes.Contains(a, []byte("previous_reminders_invalidated")) || !bytes.Equal(a, manage("move_occurrence", 1, move, k, "")) {
		t.Fatal("move replay")
	}
	manage("move_occurrence", 1, move, uuid.New(), "409")
	manage("create_reminder", 1, reminder, uuid.New(), "409")
	for i, kind := range []string{"skip_occurrence", "complete_occurrence"} {
		manage(kind, 1, map[string]any{"Occurrence": slots[i+1].ID, "SlotVersion": 1}, uuid.New(), "")
	}
	after := readSlots()
	if after[0].ID != first.ID || after[0].Version != 2 || after[0].Start != "2030-07-12T12:00:00Z" || after[1].Status != "skipped" || after[2].Status != "completed" {
		t.Fatal(after)
	}
	input := map[string]any{"ticket_id": data.Ticket}
	invoke := func(action, want string) remote.Response {
		t.Helper()
		b, err := json.Marshal(input)
		must(err)
		return call(string(b), want, action)
	}
	ticket := invoke("context", "")
	if ticket.Version != 1 || ticket.Snapshot == nil || len(ticket.Context) == 0 {
		t.Fatal("context missing")
	}
	input["row_version"], input["snapshot_id"], input["request_id"] = ticket.Version, ticket.Snapshot, uuid.New()
	claim := invoke("claim", "")
	if claim.Version != 2 || invoke("claim", "").Version != 2 {
		t.Fatal("claim replay")
	}
	input["request_id"] = uuid.New()
	invoke("claim", "409")
	input["workspace_report"] = map[string]string{"mode": "isolated"}
	input["row_version"] = claim.Version
	start := invoke("start", "")
	if start.Execution == nil || start.State != "in_progress" {
		t.Fatal("no execution")
	}
	binding, err = session.call("resume-check", remote.Request{})
	must(err)
	native = second
	foreign := invoke("context", "")
	if foreign.Execution != nil || foreign.Assigned {
		t.Fatal("sibling inherited task")
	}
	native = initial
	if !binding.Busy {
		t.Fatal("active writer not detected")
	}
	delete(input, "workspace_report")
	input["execution_id"], input["row_version"], input["request_id"], input["summary"] = start.Execution, start.Version, uuid.New(), "test progress"
	invoke("report", "HTTPS connection failed")
	if invoke("report", "").Provenance != "agent_report" {
		t.Fatal("missing report provenance")
	}
	trace := invoke("evidence", "")
	if trace.Provenance != "ledger" || !strings.Contains(string(trace.Evidence), start.Execution.String()) {
		t.Fatal("missing execution trace")
	}
	invoke("report", "")
	input["summary"] = "different"
	invoke("report", "409")
	input["request_id"] = uuid.New()
	invoke("complete", "400")
	input["request_id"] = uuid.New()
	proof := map[string]string{}
	for i := 1; i < 100; i++ {
		proof[fmt.Sprintf("AC-%d", i)] = strings.Repeat("测", 12)
	}
	input["evidence"] = proof
	invoke("complete", "400")
	input["request_id"] = uuid.New()
	proof["AC-100"] = strings.Repeat("测", 12)
	input["summary"] = "isolated acceptance"
	sizeInput, err := json.Marshal(input)
	must(err)
	call(string(sizeInput), "", "complete", "--check-size")
	readState := func() string { return call(fmt.Sprintf(`{"ticket_id":"%s"}`, data.Ticket), "", "context").State }
	if readState() != "in_progress" {
		t.Fatal("preflight submitted work")
	}
	if invoke("complete", "").State != "done" || invoke("complete", "").State != "done" || readState() != "done" {
		t.Fatal("completion replay or readback")
	}
	_, err = fmt.Fprintln(stdin, "revoke")
	must(err)
	reply, err := reader.ReadString('\n')
	must(err)
	if strings.TrimSpace(reply) != "revoked" {
		t.Fatal("failed revocation or duplicate report")
	}
	call("", "401", "status")
	fileCall("get", "401")
	ideaCall("idea_get", uuid.Nil, 0, "{}", "401")
	native = second
	call("", "401", "status")
	fileCall("get", "401")
	ideaCall("idea_get", uuid.Nil, 0, "{}", "401")
	native = initial
	alive, err := peer("status", remote.Request{})
	must(err)
	if alive.Device == login.Device || alive.Device == uuid.Nil {
		t.Fatal("peer lost after targeted revocation")
	}
	t.Log("Independent peer remained authorized after Windows revocation")
	delete(input, "evidence")
	input["summary"] = "test progress"
	invoke("report", "401")
	_, err = fmt.Fprintln(stdin, "done")
	must(err)
	must(server.Wait())
}

// Exercise the actual Windows launcher without opening a user's real session.
func testLauncher(t *testing.T, ctx context.Context, dir, exe, native, issued string, project, device, session uuid.UUID) {
	t.Helper()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(exec.CommandContext(ctx, "go", "build", "-o", filepath.Join(dir, "codex.exe"), "./testdata/recorder").Run())
	meta, err := json.Marshal(map[string]any{"type": "session_meta", "payload": map[string]string{"id": native, "cwd": dir}})
	must(err)
	must(os.Mkdir(filepath.Join(dir, "sessions"), 0700))
	must(os.WriteFile(filepath.Join(dir, "sessions", "rollout-test-"+native+".jsonl"), meta, 0600))
	launch := func(args ...string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, exe, args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "LOCALAPPDATA="+dir, "APPDATA="+dir, "CODEX_HOME="+dir, "CODEX_THREAD_ID=", "PATH="+dir)
		return cmd.Output()
	}
	target := strings.Join([]string{project.String(), device.String(), session.String(), native}, "/")
	direct, err := launch("open-uri", issued)
	must(err)
	if _, err = launch("open-uri", issued); err == nil {
		t.Fatal("replayed issued link")
	}
	copied, err := launch("resume-ticket", target)
	must(err)
	if _, err = launch("open-uri", ticketPrefix+target+"/"+uuid.NewString()); err == nil {
		t.Fatal("unissued ticket link")
	}
	link, err := launch("resume-link", native)
	must(err)
	uri := strings.TrimSpace(string(link))
	if !strings.HasPrefix(uri, uriPrefix) || strings.Contains(uri, native) {
		t.Fatal("nonopaque URI")
	}
	recorded, err := launch("open-uri", uri)
	must(err)
	var args []string
	must(json.Unmarshal(recorded, &args))
	if string(direct) != string(copied) || string(copied) != string(recorded) || !slices.Equal(args, []string{dir, "--no-daemon", "resume", "--cd", dir, native}) {
		t.Fatal("unexpected working directory or arguments")
	}
	if _, err = launch("open-uri", uri); err == nil {
		t.Fatal("replayed link")
	}
}
