package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"embed"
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
		if p, err := threadProfile(dir, native); err == nil && p.Native == native && p.Token != "" {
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

const skillV3 = skillV2 + `
For project planning use overview and history. Use manage only with plan:write.
Read context again after claim and after a handoff or retarget. Use block for
an actual blocker and ack after reviewing changed requirements. Submit complete
with evidence keyed by acceptance ID. For repository work verify pushed commits
and a merged PR on the effective target, then include merges with pr, head,
result and contribution. Read context again to verify completion. Keep local
desktop tickets in their original system until the owner migrates them.
`

//go:embed SKILL.md
var skillCurrent string

var modified = errors.New("unmanaged or modified Skill preserved")

const skillFile = "SKILL.md"

// Compare only bundled revisions, allowing Windows checkout line endings.
func previousSkill(data []byte) bool {
	if bytes.Equal(data, []byte(skillV1)) || bytes.Equal(data, []byte(skillV2)) || bytes.Equal(data, []byte(skillV3)) {
		return true
	}
	switch fmt.Sprintf("%x", sha256.Sum256(bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n")))) {
	case "e14bbb2a2dc7b7fe3d06adcd279014e7f396a0d1e4d5d4596c70ee5944219050", // unified entry before split
		"b7bc6f83d6713840bcd0d5254c11ea72631f1e20715169fe6d142a88c56e2b48", // installed pre-continuation entry
		"31a9212100e5d6f363db2ecb663d9800c041bf458b05cdf2556389736ca25735", // before integrated Ideas editing guidance
		"c3d54bf84dfd9dec6e90d58649427057509f34d956f6c874bcc8803a6f00c39e", // before Space charter
		"484b0d16700e8b6a6dc02568841d87e1dde30fa74e4615c8f596c91a53527073",
		"c5d9fd1171f36a665a2fe8b8285dba9e2e27e680de0598689f7b2d1b37e07d13",
		"70d78b9f02f56435fc1643308d9f93d2c7ddac7f6a62cc8fb67d4b3946d9fcfa",
		"99ccd0ca25e2d3f876438e3c985cb9a9a76a5e3589144415e7b982bfd4c31243",
		"6add5bcf7124d4751bf78ea95a03f14aaee25e664cd29dd3e8c5811dfad78350",
		"dbd18debe8db3c63699ba91ffbf7127424b120217ebea106af93598ae3a8abe5",
		"c61aea7f5c3074c511e8f261b0985a8a6f8a567c7544537974299c3ce1d6ff57",
		"e62ef71172e95211cc7eb901d303d9f14b9b5382e16b68b02d11faf031100749", // Idea recovery
		"0c2b8d501a214e5a565480026b2e95f7a028b3caf7ca77bfec024acf5307c40b", // Idea Pocket
		"e36a2552c23382e90032986703354ef2e5458fad2ee64ab9b09b98a9b8e0f4df", // delivery approval
		"09f502abf249539f728109b986ae43a7616c5e413385499e22beb16413301d9a", // delivery ledger v1
		"93d2699fcb8a787ec08ca96b377f8a3996c9ad15e2a026f183fda6feca704a8a", // pre-discovery
		"fc9ed9cad2d61add9c2699ce714cc7bd3397aa512a0ba76ff8cc0c19d3b7cbed", // project discovery
		"d6ec31b80b0aba1cdfd36873a62308797403652b25fd0e3d4da65ffe475b1d0d", // pre-pagination
		"d4c5dada767b1f823b5e1ec095d241a4b76ab8fc640829f6ac944d7d448cebad", // pagination
		"1a3945d9c41f89d115b808105be74bc9b7ebd0330993e96fa98a4068f54d5d6a", // blocked continuation on the production baseline
		"ac0f8856aea0516a62da79bdab2dc14b6194c85a934e3c5be922c9320f62cefe": // blocked continuation on main
		return true
	}
	return false
}

//go:embed skills/*/*.md
var modules embed.FS

func manageSkill(home, action string, w io.Writer) error {
	return manageSelection(home, action, "", w)
}

func manageSelection(home, action, name string, w io.Writer) error {
	if action != "install" && action != "update" && action != "sync" && action != "list" {
		return invalid
	}
	// Keep standalone install/update compatible with the original single entry.
	if name == "" && (action == "install" || action == "update") {
		name = "witchup"
	}
	dirs, err := modules.ReadDir("skills")
	if err != nil {
		return err
	}
	found := false
	for _, dir := range dirs {
		if name != "" && name != dir.Name() {
			continue
		}
		found = true
		// Write references before exposing the entry point to a host.
		for _, file := range []string{"guide.md", skillFile} {
			data, err := modules.ReadFile("skills/" + dir.Name() + "/" + file)
			if err != nil {
				return err
			}
			if err = writeSkillFile(home, action, dir.Name(), file, string(data), w); err != nil {
				return fmt.Errorf("%s/%s: %w", dir.Name(), file, err)
			}
		}
	}
	if name != "" && name != "witchup" {
		if !found {
			return invalid
		}
		return nil
	}
	if err := writeSkillFile(home, action, "witchup", skillFile, skillCurrent, w); err != nil {
		return err
	}
	if action != "sync" || name != "" {
		return nil
	}
	for _, name := range []string{"witchup-remote", "witchup-codex"} {
		if err := retireSkill(home, name); err != nil {
			return fmt.Errorf("witchup installed; review preserved %s: %w", name, err)
		}
	}
	_, err = fmt.Fprintln(w, "witchup sync complete")
	return err
}

// Retire known originals only after the new entry point is in place.
func retireSkill(home, name string) error {
	root, err := os.OpenRoot(home)
	if err != nil {
		return err
	}
	defer root.Close()
	for _, part := range []string{".agents", "skills", name} {
		info, err := root.Lstat(part)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return modified
		}
		child, err := root.OpenRoot(part)
		if err != nil {
			return err
		}
		defer child.Close()
		root = child
	}
	info, err := root.Lstat(skillFile)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil || !info.Mode().IsRegular() || info.Size() > 65536 {
		return modified
	}
	data, err := root.ReadFile(skillFile)
	if err != nil {
		return err
	}
	if name == "witchup-codex" {
		// Exact desktop build. Locally generated variants require review.
		if fmt.Sprintf("%x", sha256.Sum256(data)) != "8ed4872a1d7c83fb5cae5a19b9e6e7fca07a5ee9bbbbb765cede2b929f7435d0" {
			return modified
		}
	} else if string(data) != skillV1 && string(data) != skillV2 && string(data) != skillV3 {
		return modified
	}
	backup := "previous-" + uuid.NewString() + ".bak"
	if err = root.Rename(skillFile, backup); err != nil {
		return err
	}
	saved, err := root.ReadFile(backup)
	if err != nil || !bytes.Equal(saved, data) {
		return modified
	}
	return nil
}

func writeSkillFile(home, action, name, file, content string, w io.Writer) error {
	if action == "list" {
		status, err := skillStatus(home, name, file, content)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(w, "%s/%s %x %s\n", name, file, sha256.Sum256([]byte(content)), status)
		return err
	}
	if !filepath.IsAbs(home) || (action != "install" && action != "update" && action != "sync") {
		return invalid
	}
	root, err := os.OpenRoot(home)
	if err != nil {
		return err
	}
	defer root.Close()
	for _, component := range []string{".agents", "skills", name} {
		if action != "update" {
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
	existing, err := root.Lstat(file)
	if err == nil {
		if !existing.Mode().IsRegular() || existing.Size() > 1<<20 {
			return modified
		}
		data, err := root.ReadFile(file)
		if err != nil {
			return err
		}
		if bytes.Equal(data, []byte(content)) {
			_, err = fmt.Fprintln(w, "already current")
			return err
		}
		if action == "install" || name != "witchup" || !previousSkill(data) {
			return modified
		}
		// Move aside before exclusive creation. A concurrent editor's changes
		// stay in the backup even if the second comparison fails.
		backup := "previous-" + uuid.NewString() + ".bak"
		if err = root.Rename(file, backup); err != nil {
			return err
		}
		old, err := root.ReadFile(backup)
		if err != nil || !bytes.Equal(old, data) {
			return fmt.Errorf("changed during update, preserved in %s", backup)
		}
		fmt.Fprintln(w, "previous revision saved in", backup)
	} else if !errors.Is(err, os.ErrNotExist) || action == "update" {
		return modified
	}
	f, err := root.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, writeErr := io.WriteString(f, content)
	if err = f.Close(); err != nil {
		return err
	}
	if writeErr != nil {
		return writeErr
	}
	_, err = fmt.Fprintln(w, "installed", name, file)
	return err
}

// Inventory never creates directories or follows links outside the skill tree.
func skillStatus(home, name, file, content string) (string, error) {
	root, err := os.OpenRoot(home)
	if err != nil {
		return "", err
	}
	defer root.Close()
	for _, part := range []string{".agents", "skills", name, file} {
		info, err := root.Lstat(part)
		if errors.Is(err, os.ErrNotExist) {
			return "missing", nil
		}
		if err != nil {
			return "", err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return "protected", nil
		}
		if part == file {
			if !info.Mode().IsRegular() || info.Size() > 1<<20 {
				return "protected", nil
			}
			data, err := root.ReadFile(file)
			if err != nil {
				return "", err
			}
			if string(data) == content {
				return "current", nil
			}
			if name == "witchup" && previousSkill(data) {
				return "updatable", nil
			}
			return "protected", nil
		}
		child, err := root.OpenRoot(part)
		if err != nil {
			return "", err
		}
		defer child.Close()
		root = child
	}
	return "", invalid
}
