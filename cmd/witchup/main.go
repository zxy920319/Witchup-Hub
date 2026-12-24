package main

import (
	"bytes"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/zxy920319/witchup/internal/remote"
)

type profile struct {
	Origin  string
	Project uuid.UUID
	Native  string
	Roots   []byte
	Token   string
}

var invalid = errors.New("invalid input or profile")

func validOrigin(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && raw == "https://"+u.Host && !strings.ContainsAny(u.Host, "%, \t")
}

type coreHTTPError int

func (e coreHTTPError) Error() string { return fmt.Sprintf("Core returned HTTP %d", int(e)) }

func (p profile) call(action string, in remote.Request) (remote.Response, error) {
	var out remote.Response
	if !validOrigin(p.Origin) || p.Project == uuid.Nil || p.Native == "" || p.Token == "" {
		return out, invalid
	}
	client, err := p.httpsClient()
	if err != nil {
		return out, err
	}
	if action == "files" {
		client.Timeout = 55 * time.Second
	}
	return p.callWithClient(client, action, in)
}

func (p profile) httpsClient() (*http.Client, error) {
	cfg := &tls.Config{MinVersion: tls.VersionTLS12}
	if len(p.Roots) > 0 {
		cfg.RootCAs = x509.NewCertPool()
		if !cfg.RootCAs.AppendCertsFromPEM(p.Roots) {
			return nil, invalid
		}
	}
	client := &http.Client{Timeout: 20 * time.Second, Transport: &http.Transport{TLSClientConfig: cfg, DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return client, nil
}
func (p profile) encodeRequest(action string, in remote.Request) ([]byte, error) {
	in.Project, in.Native = p.Project, p.Native
	b, err := json.Marshal(in)
	if err != nil {
		return nil, invalid
	}
	if limit := remote.RequestLimit(action); int64(len(b)) > limit {
		return nil, fmt.Errorf("%s request exceeds %d bytes including session metadata (excess bytes: %d)", action, limit, int64(len(b))-limit)
	}
	return b, nil
}

func (p profile) callWithClient(client *http.Client, action string, in remote.Request) (remote.Response, error) {
	var out remote.Response
	b, err := p.encodeRequest(action, in)
	if err != nil {
		return out, err
	}
	req, err := http.NewRequest("POST", p.Origin+remote.Prefix+action, bytes.NewReader(b))
	if err != nil {
		return out, invalid
	}
	req.Header.Set("Authorization", "Bearer "+p.Token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", p.Origin)
	req.Header.Set("Witchup-Version", remote.Version)
	res, err := client.Do(req)
	if err != nil {
		return out, errors.New("HTTPS connection failed; retry writes with the original request_id")
	}
	defer res.Body.Close()
	if res.Header.Get("Witchup-Version") != remote.Version {
		return out, errors.New("incompatible Core version")
	}
	if action == "files" && res.StatusCode == 503 {
		var problem struct{ Code string }
		if json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&problem) == nil {
			switch problem.Code {
			case "volume_unavailable", "volume_not_writable", "volume_full", "digest_mismatch":
				return out, fmt.Errorf("FileStore: %s", problem.Code)
			}
		}
		return out, errors.New("FileStore unavailable, reconcile before retrying")
	}
	if res.StatusCode == 422 {
		var gap struct{ Delivery string }
		if json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&gap) == nil && gap.Delivery != "" {
			return out, fmt.Errorf("delivery: %s", gap.Delivery)
		}
	}
	if res.StatusCode == 409 && action == "manage" && in.Kind == "idea_write" {
		var conflict struct{ Version int64 }
		if json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&conflict) == nil && conflict.Version > 0 {
			return out, fmt.Errorf("Core returned HTTP 409: current idea version %d; compare versions before retrying", conflict.Version)
		}
	}
	if res.StatusCode == 409 && action == "manage" && in.Kind == "task" {
		var preview struct {
			Preview   string
			Ancestors []struct {
				ID      uuid.UUID
				Version int64
				Title   string
			}
		}
		if json.NewDecoder(io.LimitReader(res.Body, remote.ResponseLimit)).Decode(&preview) == nil && len(preview.Ancestors) > 0 {
			raw, _ := json.Marshal(preview)
			return out, fmt.Errorf("owner confirmation required before reopening, no task created: %s", raw)
		}
	}
	if res.StatusCode != 200 {
		return out, coreHTTPError(res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, remote.ResponseLimit+1))
	if len(body) > remote.ResponseLimit {
		return out, fmt.Errorf("%s response exceeds %d bytes; use a narrower query and reconcile writes before retrying", action, remote.ResponseLimit)
	}
	if err != nil || json.Unmarshal(body, &out) != nil || out.Session == uuid.Nil || out.Device == uuid.Nil {
		return remote.Response{}, errors.New("invalid Core response")
	}
	return out, nil
}

func save(path string, p profile) error {
	data, err := json.Marshal(p)
	if err != nil {
		return invalid
	}
	defer clear(data)
	sealed, err := protect(data, false)
	if err != nil {
		return errors.New("profile encryption unavailable")
	}
	dir := filepath.Dir(path)
	if os.MkdirAll(dir, 0700) != nil {
		return invalid
	}
	f, err := os.CreateTemp(dir, ".remote-*")
	if err != nil {
		return invalid
	}
	defer os.Remove(f.Name())
	_, err = f.Write(sealed)
	if f.Close() != nil || err != nil || os.Rename(f.Name(), path) != nil {
		return errors.New("cannot save profile")
	}
	return nil
}
func load(path string) (profile, error) {
	var p profile
	data, err := os.ReadFile(path)
	if err != nil {
		return p, invalid
	}
	plain, err := protect(data, true)
	defer clear(plain)
	if err != nil || json.Unmarshal(plain, &p) != nil {
		return profile{}, invalid
	}
	return p, nil
}
func profilePath(dir, native string) string {
	return filepath.Join(dir, "Witchup", fmt.Sprintf("remote-%x.dpapi", sha256.Sum256([]byte(native))))
}

// A shared file is only written after Core confirms the Owner explicitly
// granted device access. Keep explicit per-thread profiles authoritative.
func devicePath(dir string) string { return filepath.Join(dir, "Witchup", "codex-device.dpapi") }
func threadProfile(dir, native string) (profile, error) {
	if native == "" || dir == "" {
		return profile{}, invalid
	}
	path := profilePath(dir, native)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		p, e := load(path)
		if e != nil || p.Native != native {
			return profile{}, invalid
		}
		return p, nil
	}
	if id, err := uuid.Parse(native); err != nil || id == uuid.Nil || id.String() != native {
		return profile{}, invalid
	}
	p, err := load(devicePath(dir))
	if err != nil || p.Native != "" || p.Token == "" {
		return profile{}, invalid
	}
	p.Native = native
	return p, nil
}

func run(args []string, dir, native string, stdin io.Reader, stdout io.Writer) error {
	flag, rest, err := takeSessionFlag(args)
	if err != nil {
		return err
	}
	args = rest
	if len(args) > 0 && args[0] == "dsh" {
		session, err := selectDSHSession(flag, os.Getenv)
		if err != nil {
			return err
		}
		id, idErr := identityFrom("dsh", "dsh", session)
		if idErr == nil {
			activeSession = id
		}
		return dshCommand(args[1:], dir, session, stdin, stdout)
	}
	if sessionlessCommand(args) {
		native = optionalSessionNative(flag, native)
		return boundCommand(args, dir, native, stdin, stdout)
	}
	if flag != "" {
		id, err := identityFrom("generic", "--session", flag)
		if err != nil {
			return err
		}
		native = id.Native
		activeSession = id
	} else if native == "" {
		id, _, err := resolveSession(args, os.Getenv)
		if err != nil {
			return err
		}
		native = id.Native
		activeSession = id
	} else if activeSession.Native != native {
		activeSession = currentIdentity(native)
	}
	if strings.HasPrefix(native, "dsh:") {
		return invalid
	}
	return boundCommand(args, dir, native, stdin, stdout)
}

func optionalSessionNative(flag, native string) string {
	if flag != "" {
		id, err := identityFrom("generic", "--session", flag)
		if err != nil || strings.HasPrefix(id.Native, "dsh:") {
			return ""
		}
		activeSession = id
		return id.Native
	}
	if native != "" && !strings.HasPrefix(native, "dsh:") {
		return native
	}
	id, _, err := resolveSession(nil, os.Getenv)
	if err != nil || id.Native == "" || strings.HasPrefix(id.Native, "dsh:") {
		return ""
	}
	activeSession = id
	return id.Native
}

func boundCommand(args []string, dir, native string, stdin io.Reader, stdout io.Writer) error {
	if len(args) > 0 && args[0] == "desktop" {
		return desktopCommand(args[1:], dir, stdin, stdout)
	}
	if len(args) == 1 && args[0] == "idea-draft" {
		return ideaDraft(stdin, stdout)
	}
	var device uuid.UUID
	if len(args) >= 3 && args[0] == "--device" {
		id, e := uuid.Parse(args[1])
		if e != nil || id == uuid.Nil || id.String() != args[1] || dir == "" || native == "" || (args[2] != "projects" && args[2] != "--project") {
			return invalid
		}
		device = id
		dir = deviceDir(dir, id)
		args = args[2:]
	}
	if len(args) == 3 && args[0] == "connect" {
		return connect(dir, native, args[1], args[2], stdout)
	}
	if len(args) > 0 && args[0] == "projects" && (len(args) == 1 || len(args) == 2 && (args[1] == "--access" || args[1] == "--diagnostics")) {
		return projects(dir, native, stdout, device, args[len(args)-1])
	}
	if len(args) >= 3 && args[0] == "--project" {
		id, e := uuid.Parse(args[1])
		if e != nil || id == uuid.Nil || args[1] != id.String() || native == "" || dir == "" {
			return invalid
		}
		args = args[2:]
		if args[0] == "config" && (len(args) < 3 || args[2] != id.String()) {
			return invalid
		}
		slot := filepath.Join(dir, "Witchup", "projects", id.String())
		if args[0] != "config" {
			// A selected project may use its own slot or the matching default,
			// never a token issued for another project.
			if _, err := os.Stat(slot); os.IsNotExist(err) {
				slot = dir
			}
			p, err := threadProfile(slot, native)
			if err != nil || p.Project != id {
				return invalid
			}
		}
		if args[0] == "sync-access" && len(args) == 1 {
			hub, err := threadProfile(slot, native)
			if err != nil || hub.Project != id {
				return invalid
			}
			return hub.syncAccess(dir, device, stdout)
		}
		if args[0] == "memory" {
			if len(args) != 2 {
				return invalid
			}
			hub, err := threadProfile(slot, native)
			if err != nil || hub.Project != id {
				return invalid
			}
			product, err := load(filepath.Join(dir, "Witchup", "products", "memory", id.String()+".dpapi"))
			if err != nil {
				return memoryDenied
			}
			return hub.memory(product, device, args[1], stdin, stdout)
		}
		dir = slot
	}
	if len(args) > 0 && (args[0] == "resume-ticket" || args[0] == "resume-link" || args[0] == "open-uri" || args[0] == "register-uri") {
		return resumeCommand(args, dir, native, stdout)
	}
	if len(args) == 1 && args[0] == "doctor" {
		return doctor(dir, native, stdout)
	}
	if (len(args) == 2 || len(args) == 3) && args[0] == "skill" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		if len(args) == 3 {
			if args[2] == "" {
				return invalid
			}
			return manageSelection(home, args[1], args[2], stdout)
		}
		return manageSkill(home, args[1], stdout)
	}
	if len(args) == 0 || dir == "" || native == "" {
		return missingSession()
	}
	path := profilePath(dir, native)
	action := args[0]
	if action == "config" {
		if len(args) != 3 && len(args) != 4 || !validOrigin(args[1]) {
			return invalid
		}
		project, err := uuid.Parse(args[2])
		if err != nil || project == uuid.Nil {
			return invalid
		}
		p := profile{Origin: args[1], Project: project, Native: native}
		if len(args) == 4 {
			p.Roots, err = os.ReadFile(args[3])
			if err != nil || len(p.Roots) == 0 || !x509.NewCertPool().AppendCertsFromPEM(p.Roots) {
				return invalid
			}
		}
		return save(path, p)
	}
	sizeOnly := len(args) == 2 && action == "complete" && args[1] == "--check-size"
	if len(args) != 1 && action != "setup" && !sizeOnly {
		return invalid
	}
	p, err := threadProfile(dir, native)
	if err != nil || p.Native != native {
		return invalid
	}
	if action == "desktop-dispatch" || action == "desktop-status" || action == "desktop-cancel" {
		return p.desktopExchange(strings.TrimPrefix(action, "desktop-"), uuid.Nil, stdin, stdout)
	}
	if action == "setup" {
		return setupCommand(p, args, dir, stdout)
	}
	var in remote.Request
	previousToken := p.Token
	switch action {
	case "login":
		b, err := io.ReadAll(io.LimitReader(stdin, 71))
		if err != nil || len(b) > 70 {
			return invalid
		}
		p.Token = strings.TrimSpace(string(b))
		if len(p.Token) != 68 || !strings.HasPrefix(p.Token, "wu2_") {
			return invalid
		}
		action = "status"
	case "status", "overview":
	case "files", "approve-delivery", "manage", "history", "evidence", "context", "claim", "start", "report", "complete", "block", "resume", "ack", "handoff", "retarget":
		limit := remote.RequestLimit(action)
		b, err := io.ReadAll(io.LimitReader(stdin, limit+1))
		if int64(len(b)) > limit {
			return fmt.Errorf("%s input exceeds %d bytes", action, limit)
		}
		if err != nil {
			return invalid
		}
		dec := json.NewDecoder(bytes.NewReader(b))
		dec.DisallowUnknownFields()
		if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF || in.Native != "" || in.Project != uuid.Nil {
			return invalid
		}
		if action == "approve-delivery" {
			if err := approvalRequest(&in); err != nil {
				return err
			}
			action = "manage"
		}
	default:
		return invalid
	}
	if sizeOnly {
		body, err := p.encodeRequest(action, in)
		if err != nil {
			return err
		}
		n := int64(len(body))
		limit := remote.RequestLimit(action)
		return json.NewEncoder(stdout).Encode(map[string]int64{"request_bytes": n, "limit_bytes": limit, "remaining_bytes": limit - n})
	}
	if action == "files" && in.Kind == "extract" {
		result, e := extractMaterial(in, p.call)
		if e != nil {
			return e
		}
		return json.NewEncoder(stdout).Encode(result)
	}
	out, err := p.call(action, in)
	if err != nil {
		if err.Error() == "Core returned HTTP 403" {
			return fmt.Errorf("%w: access denied for %s; verify session and project grants", err, action)
		}
		if in.Ticket != uuid.Nil && action != "context" && (err.Error() == "Core returned HTTP 409" || action == "complete" && err.Error() == "Core returned HTTP 400") {
			fresh, readErr := p.call("context", remote.Request{Ticket: in.Ticket, Project: in.Project, Native: in.Native})
			if readErr != nil {
				return fmt.Errorf("%w: context refresh failed (%v); no retry submitted", err, readErr)
			}
			if fresh.Continuable != nil && fresh.State == "in_progress" && in.Kind == "" && (action == "claim" || action == "start") {
				return fmt.Errorf("%w: another session is running this ticket. If explicitly requested, read context and history, then start with kind=continue_active and execution_id from continuable_execution_id", err)
			}
			if fresh.Version != in.Version || fresh.Snapshot == nil || *fresh.Snapshot != in.Snapshot {
				return fmt.Errorf("%w: refreshed %s version %d; compare current requirements and assignment before retrying", err, fresh.State, fresh.Version)
			}
			if action == "claim" && (fresh.State == "done" || fresh.State == "in_progress" && !fresh.Assigned && fresh.Execution == nil) {
				return fmt.Errorf("%w: check history and assignment. For completed or manually started owner work, use manage kind=continue_work_preview and continue_work only with explicit owner authorization", err)
			}
			if action == "complete" {
				var req struct {
					Ticket struct {
						Definition struct {
							Goal       string
							GoalSource string `json:"goal_source"`
							Acceptance []struct {
								ID       string
								Required bool
							}
						}
					}
				}
				if json.Unmarshal(fresh.Context, &req) == nil {
					d := req.Ticket.Definition
					if d.Goal != "" || d.GoalSource != "" {
						if in.Evidence["goal.status"] != "achieved" || strings.TrimSpace(in.Evidence["goal.result"]) == "" || strings.TrimSpace(in.Evidence["goal.evidence"]) == "" || strings.TrimSpace(in.Evidence["goal.gaps"]) == "" {
							return fmt.Errorf("%w: verify the current goal before completion and supply goal.status=achieved, goal.result, goal.evidence and goal.gaps", err)
						}
					}
					for _, ac := range req.Ticket.Definition.Acceptance {
						if ac.Required && strings.TrimSpace(in.Evidence[ac.ID]) == "" {
							return fmt.Errorf("%w: missing evidence for %q; verify the result before completion", err, ac.ID)
						}
					}
				}
			}
			return fmt.Errorf("%w: refreshed version unchanged; check assignment, execution and request key", err)
		}
		return err
	}
	if args[0] == "login" {
		if out.CodexDevice {
			// Move a successful device login out of the thread-specific config.
			// Only discard the bootstrap file when it still matches this login.
			shared := p
			shared.Native = ""
			if err = save(devicePath(dir), shared); err != nil {
				return err
			}
			if current, e := load(path); e == nil && current.Token == previousToken && current.Native == native && current.Origin == p.Origin && current.Project == p.Project && bytes.Equal(current.Roots, p.Roots) {
				if err = os.Remove(path); err != nil {
					return err
				}
			}
		} else if err = save(path, p); err != nil {
			return err
		}
	}
	if args[0] == "status" || args[0] == "login" {
		return writeStatus(stdout, currentIdentity(native), out, "authorized")
	}
	return json.NewEncoder(stdout).Encode(out)
}

func writeStatus(stdout io.Writer, id sessionIdentity, out any, authorization string) error {
	raw, err := json.Marshal(out)
	if err != nil {
		return err
	}
	var payload map[string]any
	if json.Unmarshal(raw, &payload) != nil {
		return json.NewEncoder(stdout).Encode(out)
	}
	payload["agent"] = id.Agent
	payload["session_source"] = id.Source
	payload["agent_session_id"] = id.Raw
	payload["native_id"] = id.Native
	payload["authorization"] = authorization
	return json.NewEncoder(stdout).Encode(payload)
}

func main() {
	dir, _ := os.UserConfigDir()
	if err := run(os.Args[1:], dir, "", os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func approvalRequest(in *remote.Request) error {
	var c struct {
		Release, Product, Version, Environment, Scope, Evidence string
		Tickets                                                 []string
		Action, Stage                                           string
	}
	dec := json.NewDecoder(bytes.NewReader(in.Task))
	dec.DisallowUnknownFields()
	if in.Key == uuid.Nil || in.Version < 1 || in.Kind != "" || dec.Decode(&c) != nil || c.Action != "" || c.Stage != "" || c.Release == "" || c.Product == "" || c.Version == "" || c.Environment == "" || c.Scope == "" || len(c.Tickets) == 0 || strings.TrimSpace(c.Evidence) == "" {
		return invalid
	}
	c.Action, c.Stage = "agent_approve", "approved"
	in.Kind = "delivery"
	in.Task, _ = json.Marshal(c)
	return nil
}
