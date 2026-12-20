package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	d "github.com/zxy920319/witchup/internal/desktop"
	"github.com/zxy920319/witchup/internal/remote"
)

// The two native hosts share only protocol frames. Only the Agent side gets
// a synthetic thread profile. Owner credentials never leave the Linux fixture.
func testDesktop(t *testing.T, ctx context.Context, link, dir, exe, origin, cert, native string, project, ticket uuid.UUID, control io.Writer, server *bufio.Reader, agent func(string, string, ...string) remote.Response) {
	t.Helper()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	frame := func(v any) string { b, err := json.Marshal(v); must(err); return string(b) }
	line := func(r *bufio.Reader) []byte {
		t.Helper()
		b, err := r.ReadBytes('\n')
		must(err)
		return bytes.TrimSpace(b)
	}
	send := func(w io.Writer, s string) { t.Helper(); _, err := fmt.Fprintln(w, s); must(err) }
	if os.Getenv("WITCHUP_TEST_WINDOW") == "offline" {
		send(control, "desktop-offline")
	} else {
		send(control, "desktop")
	}
	var ids [4]uuid.UUID
	must(json.Unmarshal(line(server), &ids))
	initial := agent(frame(map[string]any{"ticket_id": ticket}), "", "context")
	args := map[string]any{"ticket_id": ticket, "snapshot_id": initial.Snapshot, "row_version": initial.Version, "request_id": uuid.New()}
	claimed := agent(frame(args), "", "claim")
	args["row_version"], args["request_id"], args["workspace_report"] = claimed.Version, uuid.New(), map[string]string{"mode": "isolated"}
	started := agent(frame(args), "", "start")
	if started.Execution == nil || started.Snapshot == nil {
		t.Fatal("missing active execution")
	}
	execution := *started.Execution
	target := d.Target{Workspace: ids[0], Project: project, Device: ids[2], Operator: ids[1], Ticket: ticket, Execution: execution, Snapshot: *started.Snapshot, Revision: started.Version}
	// The native connector is optional. The ordinary Windows HTTPS test
	// continues to run independently.
	if !filepath.IsAbs(link) {
		t.Fatal("absolute test connector required")
	}
	if mode := os.Getenv("WITCHUP_TEST_WINDOW"); mode != "" {
		testWindow(t, ctx, link, exe, origin, cert, mode, dir, native, ids[3], target, control, server)
		return
	}
	host := exec.CommandContext(ctx, link, "--synthetic")
	host.Stderr = os.Stderr
	toHost, err := host.StdinPipe()
	must(err)
	stream, err := host.StdoutPipe()
	must(err)
	fromHost := bufio.NewReader(stream)
	must(host.Start())
	defer func() {
		toHost.Close()
		if host.ProcessState == nil {
			_ = host.Wait()
		}
	}()
	send(toHost, frame(target))
	send(toHost, frame(d.ID(ids[3])))
	var plan d.Plan
	must(d.Decode(line(fromHost), &plan))
	if plan.Target != target || plan.Capability != "dsh_proposal" || !plan.Valid() {
		t.Fatal("bad plan")
	}
	desktopDir := t.TempDir()
	invoke := func(positive bool, input string, command ...string) []byte {
		t.Helper()
		cmd := exec.CommandContext(ctx, exe, command...)
		base, thread := desktopDir, ""
		if command[0] != "desktop" {
			base, thread = dir, native
		}
		cmd.Env = append(os.Environ(), "APPDATA="+base, "CODEX_THREAD_ID="+thread)
		cmd.Stdin = strings.NewReader(input)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		b, err := cmd.Output()
		if positive != (err == nil) || !positive && !strings.Contains(stderr.String(), "403") {
			t.Fatalf("unexpected %s result: %v %s", command[0], err, stderr.String())
		}
		return bytes.TrimSpace(b)
	}
	device := func(op string, input []byte, ok bool) []byte {
		t.Helper()
		return invoke(ok, string(input), "desktop", op, project.String(), execution.String())
	}
	caller := func(op string, input any, ok bool) d.Status {
		t.Helper()
		b := invoke(ok, frame(input), "--project", project.String(), "desktop-"+op)
		var state d.Status
		if ok {
			must(d.Decode(b, &state))
		}
		return state
	}
	var verifier d.Hash
	must(d.Decode(invoke(true, "", "desktop", "init", project.String(), execution.String(), origin, cert), &verifier))
	owner := func(op string, input any, want string) {
		t.Helper()
		send(control, op)
		send(control, frame(input))
		if code := string(line(server)); code != want {
			t.Fatalf("owner %s: %s", op, code)
		}
	}
	offer := line(fromHost)
	device("offer", offer, false)
	unbound := plan
	unbound.Worktree[0] ^= 1
	owner("pair", d.Pair{Plan: unbound, Verifier: verifier}, "403")
	owner("pair", d.Pair{Plan: plan, Verifier: verifier}, "200")
	owner("pair", d.Pair{Plan: plan, Verifier: verifier}, "200")
	wrong := plan
	wrong.Approval = uuid.New()
	owner("pair", d.Pair{Plan: wrong, Verifier: verifier}, "403")
	grant := device("offer", offer, true)
	if !bytes.Equal(grant, device("offer", offer, true)) {
		t.Fatal("grant replay")
	}
	caller("dispatch", wrong, false)
	if caller("status", target, true).Phase != "offered" {
		t.Fatal("unapproved dispatch")
	}
	for range 2 {
		if caller("dispatch", plan, true).Phase != "dispatched" {
			t.Fatal("dispatch")
		}
	}
	send(toHost, string(grant))
	request := device("poll", grant, true)
	send(toHost, string(request))
	first := line(fromHost)
	if !bytes.Equal(first, grant) {
		t.Fatal("missing authorization recheck")
	}
	if os.Getenv("WITCHUP_TEST_DESKTOP_CANCEL") == "1" {
		state := caller("cancel", target, true)
		if !state.CancelRequested || state.Sequence != 0 {
			t.Fatal("premature stop confirmation")
		}
		send(toHost, string(device("poll", grant, true)))
		if string(line(fromHost)) != "withdrawn" {
			t.Fatal("late request accepted")
		}
		must(host.Wait())
		device("withdraw", grant, true)
		if state := caller("status", target, true); state.Available || state.Sequence != 0 || !state.CancelRequested {
			t.Fatal("unexpected effect")
		}
		caller("dispatch", plan, false)
		owner("revoke", target, "200")
		send(control, "done")
		t.Log("HTTPS: cancel between delivery and admission, permit withdrawn, no launch, no false receipt")
		return
	}
	for bytes.Equal(first, grant) {
		send(toHost, string(device("poll", grant, true)))
		first = line(fromHost)
	}
	device("receipt", first, true) // Deliberately lose the first acknowledgement.
	device("withdraw", grant, true)
	device("poll", grant, false)
	send(control, "restart-desktop")
	if string(line(server)) != "ready" {
		t.Fatal("restart")
	}
	send(toHost, "recover")
	renewed := device("offer", line(fromHost), true)
	device("receipt", first, false)
	send(toHost, string(renewed))
	for i, event := range []string{"intent", "approved", "launch", "result", "exit_ok"} {
		receipt := line(fromHost)
		var r d.Receipt
		must(d.Decode(receipt, &r))
		if r.Event != event || r.Epoch != 2 || r.SourceEpoch != 1 {
			t.Fatal("unexpected event", i)
		}
		if i == 0 {
			bad := r
			bad.Event = "result"
			device("receipt", []byte(frame(bad)), false)
		}
		ack := device("receipt", receipt, true)
		if !bytes.Equal(ack, receipt) {
			t.Fatal("bad ACK")
		}
		send(toHost, string(ack))
	}
	if string(line(fromHost)) != "done" {
		t.Fatal("missing reconciliation")
	}
	must(host.Wait())
	status := caller("status", target, true)
	if status.Phase != "exit_ok" || status.Sequence != 5 || status.Epoch != 2 {
		t.Fatal("lost receipts", status)
	}
	owner("revoke", target, "200")
	device("poll", renewed, false)
	caller("status", target, false)
	send(control, "done")
	t.Log("HTTPS: separate DPAPI profile, owner pairing, scoped agent dispatch, installed DSH, pool reopen, five receipts, replay, stale and revoked denial")
}
