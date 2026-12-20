package main

import (
	"encoding/json"
	"github.com/google/uuid"
	"github.com/zxy920319/witchup/internal/remote"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Explicit, independently launched DSH only. This selection is not evidence
// of identity. Core checks the exact registered session and its grant.
// The Desktop child never receives the selector or an Agent credential.
func dshCommand(args []string, dir, session string, in io.Reader, out io.Writer) error {
	if len(args) < 2 || dir == "" {
		return invalid
	}
	project, e := uuid.Parse(args[0])
	id, bad := uuid.Parse(strings.TrimPrefix(session, "session-"))
	if e != nil || project == uuid.Nil || project.String() != args[0] || bad != nil || id == uuid.Nil || session != "session-"+id.String() {
		return invalid
	}
	native := "dsh:" + session
	root := filepath.Join(dir, "Witchup", "dsh", project.String())
	path := profilePath(root, native)
	if args[1] == "login" {
		if len(args) != 3 && len(args) != 4 || !validOrigin(args[2]) {
			return invalid
		}
		// Never accept credentials on argv or via an echoing console.
		if f, ok := in.(*os.File); ok {
			st, err := f.Stat()
			if err != nil || st.Mode()&os.ModeCharDevice != 0 {
				return invalid
			}
		}
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			return invalid
		}
		p := profile{Origin: args[2], Native: native, Project: project}
		if len(args) == 4 {
			p.Roots, e = os.ReadFile(args[3])
			if e != nil || len(p.Roots) == 0 || len(p.Roots) > 65536 {
				return invalid
			}
		}
		b, e := io.ReadAll(io.LimitReader(in, 71))
		defer clear(b)
		if e != nil || len(b) > 70 {
			return invalid
		}
		p.Token = strings.TrimSpace(string(b))
		if len(p.Token) != 68 || !strings.HasPrefix(p.Token, "wu2_") {
			return invalid
		}
		response, e := p.call("status", remote.Request{})
		if e != nil {
			return e
		}
		if response.CodexDevice || response.Session == uuid.Nil {
			return invalid
		}
		if e = saveExclusive(path, p); e != nil {
			return e
		}
		return json.NewEncoder(out).Encode(response)
	}
	if len(args) != 2 {
		return invalid
	}
	switch args[1] {
	case "status", "overview", "context", "claim", "start", "report", "ack", "block", "resume", "desktop-dispatch", "desktop-status", "desktop-cancel":
	default:
		return invalid
	}
	p, err := load(path)
	if err != nil || p.Project != project || p.Native != native || !strings.HasPrefix(p.Token, "wu2_") {
		return invalid
	}
	return boundCommand(args[1:], root, native, in, out)
}
