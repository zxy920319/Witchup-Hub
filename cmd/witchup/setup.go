package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/zxy920319/witchup/internal/core/repository"
	"github.com/zxy920319/witchup/internal/remote"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type projectSetup struct {
	ID         uuid.UUID
	Name, Goal string
	Repository struct {
		URL  string `json:"canonical_url"`
		ID   int64
		Name string
	}
	Principles []struct {
		Title    string
		Revision int64
		Doc      uuid.UUID `json:"document_id"`
		Source   uuid.UUID `json:"source_project"`
	}
}
type setupResult struct {
	Files                       map[string]string
	Git, Remote, Target, Branch string
	RepositoryID                int64
}

func templates(p projectSetup) map[string]string {
	charter := "# Charter\n\n"
	for _, source := range p.Principles {
		charter += fmt.Sprintf("- %s · %s/%s · v%d\n", source.Title, source.Source, source.Doc, source.Revision)
	}
	if len(p.Principles) == 0 {
		charter += "No charter adopted.\n"
	}
	return map[string]string{"PROJECT.md": "# " + p.Name + "\n\n" + p.Goal + "\n\n## Status\n\n## Run\n\n## Results\n\n## Limits\n\n## Next\n\n## Working agreements\n\nStart with the requested outcome. Brainstorming, specifications and tickets are optional unless requested. Keep linked ticket requirements and project permissions. When collaboration grows, link the original merged change and record each contribution separately. Verify results and report deployment independently.\n", "CHARTER.md": charter, "docs/CHANGELOG.md": "# Change Log\n\nExport merged deliveries from the project in Witchup.\n"}
}
func runTool(dir, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GH_PROMPT_DISABLED=1")
	data, err := cmd.Output()
	if err != nil {
		return "", errors.New("operation unconfirmed")
	}
	return strings.TrimSpace(string(data)), nil
}

type tool func(string, string, ...string) (string, error)

// A deterministic private target and project marker permit reconciliation even
// when the response is lost. No ambiguous failure triggers a second POST.
func ensureRemote(root, state, target string, p projectSetup, invoke tool) (string, int64) {
	if p.Repository.ID != 0 {
		return "bound", p.Repository.ID
	}
	if !(repository.Remote{ID: 1, FullName: target}).Valid() {
		return "invalid-target", 0
	}
	org, name, _ := strings.Cut(target, "/")
	marker := "Witchup project " + p.ID.String()
	check := func() (string, int64) {
		raw, err := invoke(root, "gh", "api", "--hostname", "github.com", "repos/"+target)
		if err != nil {
			return "pending-verification", 0
		}
		var result struct {
			ID          int64
			Private     bool
			Description string
			Name        string `json:"full_name"`
		}
		if json.Unmarshal([]byte(raw), &result) != nil || result.ID <= 0 || !result.Private || !strings.EqualFold(result.Name, target) || result.Description != marker {
			return "conflict", 0
		}
		return "verified", result.ID
	}
	file := filepath.Join(state, p.ID.String()+".remote")
	if saved, e := os.ReadFile(file); e == nil {
		if string(saved) != target {
			return "conflict", 0
		}
		return check()
	} else if !os.IsNotExist(e) {
		return "pending-verification", 0
	}
	if status, id := check(); status != "pending-verification" {
		return status, id
	}
	if _, err := invoke(root, "gh", "api", "--hostname", "github.com", "orgs/"+org); err != nil {
		return "waiting-access", 0
	}
	f, e := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return "pending-verification", 0
	}
	_, e = f.WriteString(target)
	if f.Close() != nil || e != nil {
		return "pending-verification", 0
	}
	_, _ = invoke(root, "gh", "api", "--hostname", "github.com", "--method", "POST", "orgs/"+org+"/repos", "-f", "name="+name, "-F", "private=true", "-f", "description="+marker)
	return check()
}

func initialize(dir, root, target string, apply bool, p projectSetup) (setupResult, error) {
	result := setupResult{Files: map[string]string{}, Remote: "not-configured", Target: target}
	if p.ID == uuid.Nil || !filepath.IsAbs(root) {
		return result, invalid
	}
	real, err := filepath.EvalSymlinks(root)
	raw, rawErr := os.Lstat(root)
	resolved, resolvedErr := os.Stat(real)
	if err != nil || rawErr != nil || resolvedErr != nil || !raw.IsDir() || raw.Mode()&os.ModeSymlink != 0 || !os.SameFile(raw, resolved) {
		return result, invalid
	}
	git := func(args ...string) (string, error) { return runTool(real, "git", args...) }
	top, e := git("rev-parse", "--show-toplevel")
	topInfo, topErr := os.Stat(filepath.FromSlash(top))
	if e == nil && (topErr != nil || !os.SameFile(topInfo, resolved)) {
		return result, errors.New("select the repository root")
	}
	_, existing := os.Lstat(filepath.Join(real, ".git"))
	if e != nil && !os.IsNotExist(existing) {
		return result, errors.New("repository needs review")
	}
	if e == nil {
		result.Git = "existing"
	} else {
		result.Git = "uninitialized"
	}
	if p.Repository.URL != "" && p.Repository.ID == 0 {
		result.Remote = "unverified"
		result.Target = p.Repository.URL
		target = ""
	}
	if p.Repository.ID != 0 {
		result.Remote = "bound"
		result.RepositoryID = p.Repository.ID
		result.Target = p.Repository.Name
	}
	if remote, err := git("remote", "get-url", "origin"); err == nil {
		if p.Repository.ID != 0 && (repository.Remote{ID: p.Repository.ID, FullName: p.Repository.Name}).CheckURL(remote) != nil {
			return result, errors.New("origin mismatch")
		}
		if p.Repository.ID == 0 {
			result.Remote = "existing-origin"
		}
		target = ""
	}
	files := templates(p)
	var paths []string
	for path := range files {
		full := filepath.Join(real, path)
		if path == "docs/CHANGELOG.md" {
			if info, e := os.Lstat(filepath.Dir(full)); e == nil && (!info.IsDir() || info.Mode()&os.ModeSymlink != 0) {
				return result, invalid
			}
		}
		if _, err := os.Lstat(full); err == nil {
			result.Files[path] = "preserved"
		} else if os.IsNotExist(err) {
			result.Files[path] = "missing"
			paths = append(paths, path)
		} else {
			return result, err
		}
	}
	if !apply {
		return result, nil
	}
	sort.Strings(paths)
	if e != nil {
		if _, err = git("init", "-b", "main"); err != nil {
			return result, err
		}
		result.Git = "initialized"
	}
	if len(paths) > 0 {
		if _, err = git("rev-parse", "--verify", "HEAD"); err == nil {
			if dirty, e := git("status", "--porcelain"); e != nil || dirty != "" {
				return result, errors.New("use a clean setup worktree")
			}
			result.Branch = "codex/setup-" + p.ID.String()
			current, _ := git("branch", "--show-current")
			if current != result.Branch {
				if _, err = git("switch", "-c", result.Branch); err != nil {
					return result, err
				}
			}
		}
		for _, path := range paths {
			full := filepath.Join(real, path)
			if err = os.MkdirAll(filepath.Dir(full), 0755); err != nil {
				return result, err
			}
			f, e := os.OpenFile(full, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
			if e != nil {
				return result, e
			}
			_, e = f.WriteString(files[path])
			if f.Close() != nil || e != nil {
				return result, errors.New("verify incomplete file")
			}
			result.Files[path] = "created"
		}
	}
	if target != "" && p.Repository.ID == 0 {
		state := filepath.Join(dir, "Witchup", "initialization")
		if err = os.MkdirAll(state, 0700); err != nil {
			return result, err
		}
		result.Remote, result.RepositoryID = ensureRemote(real, state, target, p, runTool)
		if result.Remote == "verified" {
			if _, err = git("remote", "add", "origin", "https://github.com/"+target+".git"); err != nil {
				return result, err
			}
		}
	}
	return result, nil
}
func setupCommand(p profile, args []string, dir string, stdout io.Writer) error {
	if len(args) < 3 || len(args) > 4 || args[1] != "preview" && args[1] != "apply" {
		return invalid
	}
	out, err := p.call("overview", remote.Request{})
	if err != nil {
		return err
	}
	var project projectSetup
	if json.Unmarshal(out.Context, &project) != nil || project.ID != p.Project {
		return invalid
	}
	target := ""
	if len(args) == 4 {
		target = args[3]
	}
	result, err := initialize(dir, args[2], target, args[1] == "apply", project)
	if err != nil {
		return err
	}
	return json.NewEncoder(stdout).Encode(result)
}
