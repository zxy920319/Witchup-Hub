package main

import (
	"bufio"
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/zxy920319/witchup/internal/remote"
)

//go:embed testdata/peer.py
var peerSource []byte

type peerCall func(string, remote.Request) (remote.Response, error)

// Optional hardware run. Restrict forwarding to a single disposable HTTPS
// listener on loopback. The second device needs Python, no local Witchup service.
func secondClient(t *testing.T, ctx context.Context, p profile) peerCall {
	t.Helper()
	host := os.Getenv("WITCHUP_TEST_SSH_PEER")
	if host == "" {
		return p.call
	}
	u, err := url.Parse(p.Origin)
	if err != nil || u.Hostname() != "127.0.0.1" || u.Port() == "" || strings.HasPrefix(host, "-") {
		t.Fatal("invalid fixture endpoint")
	}
	command := "python3 -I -B -u -c 'import base64;exec(base64.b64decode(\"" + base64.StdEncoding.EncodeToString(peerSource) + "\"))'"
	proc := exec.CommandContext(ctx, "ssh", "-T", "-o", "StrictHostKeyChecking=yes", "-o", "BatchMode=yes", "-o", "ExitOnForwardFailure=yes", "-o", "ConnectTimeout=8", "-R", "127.0.0.1:0:127.0.0.1:"+u.Port(), host, command)
	input, err := proc.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	output, err := proc.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	log, err := proc.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = proc.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { input.Close(); _ = proc.Wait() })
	var port int
	lines := bufio.NewScanner(log)
	for lines.Scan() {
		if _, err = fmt.Sscanf(lines.Text(), "Allocated port %d for remote forward", &port); err == nil && port > 0 {
			break
		}
		if strings.Contains(lines.Text(), "additional check") {
			t.Fatal("SSH authentication required")
		}
	}
	if port < 1 || port > 65535 {
		t.Fatal("no SSH loopback port")
	}
	send, receive := json.NewEncoder(input), json.NewDecoder(output)
	if err = send.Encode(map[string]any{"port": port, "ca": p.Roots, "token": p.Token, "native": p.Native, "project": p.Project, "origin": p.Origin}); err != nil {
		t.Fatal(err)
	}
	return func(action string, in remote.Request) (remote.Response, error) {
		var result struct {
			Status int
			Body   remote.Response
		}
		if send.Encode(map[string]any{"action": action, "body": in}) != nil || receive.Decode(&result) != nil {
			return remote.Response{}, errors.New("SSH peer unavailable")
		}
		if result.Status != 200 {
			return remote.Response{}, fmt.Errorf("Core returned HTTP %d", result.Status)
		}
		return result.Body, nil
	}
}

func raceClaims(t *testing.T, a, b peerCall, ticket uuid.UUID) {
	t.Helper()
	req := remote.Request{Ticket: ticket}
	left, err := a("context", req)
	if err != nil {
		t.Fatal(err)
	}
	right, err := b("context", req)
	if err != nil {
		t.Fatal(err)
	}
	if left.Device == right.Device || left.Session == right.Session || left.Version != 1 || right.Version != 1 || left.Snapshot == nil || right.Snapshot == nil || *left.Snapshot != *right.Snapshot {
		t.Fatal("invalid independent context")
	}
	// Even matching request IDs do not share receipts across principals.
	req.Version, req.Snapshot, req.Key = 1, *left.Snapshot, uuid.New()
	type result struct {
		call peerCall
		res  remote.Response
		err  error
	}
	gate := make(chan struct{})
	done := make(chan result, 2)
	for _, call := range []peerCall{a, b} {
		go func() { <-gate; r, e := call("claim", req); done <- result{call, r, e} }()
	}
	close(gate)
	winner, loser := <-done, <-done
	if winner.err != nil {
		winner, loser = loser, winner
	}
	if winner.err != nil || winner.res.Version != 2 || loser.err == nil || loser.err.Error() != "Core returned HTTP 409" {
		t.Fatalf("claim race: %v / %v", winner.err, loser.err)
	}
	replay, err := winner.call("claim", req)
	if err != nil || replay.Session != winner.res.Session || replay.Version != 2 {
		t.Fatal("winner replay mismatch")
	}
	req.Key = uuid.New()
	if _, err = loser.call("claim", req); err == nil || err.Error() != "Core returned HTTP 409" {
		t.Fatal("stale claim not rejected")
	}
	for _, call := range []peerCall{a, b} {
		fresh, err := call("context", remote.Request{Ticket: ticket})
		if err != nil || fresh.Version != 2 || fresh.State != "todo" {
			t.Fatal("claim changed state or advanced version twice")
		}
	}
	t.Log("Independent agents, same native ID and key: one claim, one 409, replay and stale write verified")
}
