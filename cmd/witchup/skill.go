package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"time"

	"github.com/google/uuid"
	"github.com/zxy920319/witchup/internal/remote"
)

type diagnostics struct {
	Version string `json:"codex_version"`
	Login   string `json:"codex_login"`
	Grant   string `json:"witchup_grant"`
}

func codexBinary() (string, error) {
	path, err := exec.LookPath("codex.exe")
	if err != nil || !filepath.IsAbs(path) {
		return "", errors.New("Codex executable unavailable")
	}
	return path, nil
}

func doctor(dir, native string, w io.Writer) error {
	info := diagnostics{Login: "unknown", Grant: "unconfigured"}
	if exe, err := codexBinary(); err == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if data, err := exec.CommandContext(ctx, exe, "--version").Output(); err == nil {
			info.Version = regexp.MustCompile(`\b[0-9]+\.[0-9]+\.[0-9]+\b`).FindString(string(data))
			var exit *exec.ExitError
			err = exec.CommandContext(ctx, exe, "login", "status").Run()
			if err == nil {
				info.Login = "authenticated"
			} else if errors.As(err, &exit) && exit.ExitCode() == 1 {
				info.Login = "login_required"
			}
		}
	}
	if dir != "" && native != "" {
		if p, err := load(profilePath(dir, native)); err == nil && p.Native == native && p.Token != "" {
			info.Grant = "unverified"
			if _, err := p.call("status", remote.Request{}); err == nil {
				info.Grant = "verified"
			}
		}
	}
	return json.NewEncoder(w).Encode(info)
}

// Retain exact shipped revisions. A writable marker or a matching header
// alone is insufficient authority to replace user content.
const skillV1 = `---
name: witchup-remote
description: Use the Windows Witchup remote CLI for an explicitly requested Core v2 project task.
---

Run witchup status before working. Use the existing native session and protected
profile. Never print or request credentials. Read witchup context before claiming
a ticket. Confirm the scope, dependencies and workspace with the owner as needed.
`

const skillV2 = skillV1 + `
Pass one JSON object on stdin. For context provide ticket_id. For claim include
the same ticket_id plus snapshot_id and row_version from context and a fresh
request_id UUID. Claim only establishes assignment. Use start with updated
row_version, a new request_id and a nonempty workspace_report after checking
the workspace. Confirm the active execution before modifying files. Use report
with ticket_id, snapshot_id, execution_id, current row_version, summary and a
new request_id. Progress does not close work. Retry uncertain writes with the
original ID and payload. On conflict reread context. On revoked access stop.
`

const skillCurrent = skillV2 + `
For project planning use overview and history. Use manage only with plan:write.
Read context again after claim and after a handoff or retarget. Use block for
an actual blocker and ack after reviewing changed requirements. Submit complete
with evidence keyed by acceptance ID. For repository work verify pushed commits
and a merged PR on the effective target, then include merges with pr, head,
result and contribution. Read context again to verify completion. Keep local
desktop tickets in their original system until the owner migrates them.
`

var modified = errors.New("unmanaged or modified Skill preserved")

const skillFile = "SKILL.md"

func manageSkill(home, action string, w io.Writer) error {
	if !filepath.IsAbs(home) || (action != "install" && action != "update") {
		return invalid
	}
	root, err := os.OpenRoot(home)
	if err != nil {
		return err
	}
	defer root.Close()
	for _, component := range []string{".agents", "skills", "witchup-remote"} {
		if action == "install" {
			if err := root.Mkdir(component, 0700); err != nil && !errors.Is(err, os.ErrExist) {
				return err
			}
		}
		info, err := root.Lstat(component)
		if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return modified
		}
		child, err := root.OpenRoot(component)
		if err != nil {
			return err
		}
		defer child.Close()
		root = child
	}
	existing, err := root.Lstat(skillFile)
	if err == nil {
		if !existing.Mode().IsRegular() || existing.Size() > int64(len(skillCurrent)) {
			return modified
		}
		data, err := root.ReadFile(skillFile)
		if err != nil {
			return err
		}
		if bytes.Equal(data, []byte(skillCurrent)) {
			_, err = fmt.Fprintln(w, "already current")
			return err
		}
		if action != "update" || (!bytes.Equal(data, []byte(skillV1)) && !bytes.Equal(data, []byte(skillV2))) {
			return modified
		}
		// Move aside before exclusive creation. A concurrent editor's changes
		// stay in the backup even if the second comparison fails.
		backup := "previous-" + uuid.NewString() + ".bak"
		if err = root.Rename(skillFile, backup); err != nil {
			return err
		}
		old, err := root.ReadFile(backup)
		if err != nil || !bytes.Equal(old, data) {
			return fmt.Errorf("changed during update, preserved in %s", backup)
		}
		fmt.Fprintln(w, "previous revision saved in", backup)
	} else if !errors.Is(err, os.ErrNotExist) || action != "install" {
		return modified
	}
	f, err := root.OpenFile(skillFile, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, writeErr := io.WriteString(f, skillCurrent)
	if err = f.Close(); err != nil {
		return err
	}
	if writeErr != nil {
		return writeErr
	}
	_, err = fmt.Fprintln(w, "installed witchup-remote")
	return err
}
