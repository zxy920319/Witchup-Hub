package main

import (
	"bufio"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/zxy920319/witchup/internal/remote"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const uriPrefix = "witchup-core://resume/"

var unavailable = errors.New("resume unavailable: expired, already used or different device")
var unsupported = errors.New("unsupported Codex session or workspace")
var busy = errors.New("session has an active writer")

type action struct {
	ID, Native, Directory, Binary string
	Device, Session               uuid.UUID
	Expires                       time.Time
}

func (a action) verify(current remote.Response) error {
	if current.Busy {
		return busy
	}
	id, err := uuid.Parse(a.Native)
	if err != nil || id == uuid.Nil || id.String() != a.Native || current.Provider != "codex" || current.Device != a.Device || current.Session != a.Session || current.LocalPath != a.Directory {
		return unsupported
	}
	if !filepath.IsAbs(a.Directory) || strings.HasPrefix(a.Directory, `\\`) || filepath.Clean(a.Directory) != a.Directory {
		return unsupported
	}
	actual, err := filepath.EvalSymlinks(a.Directory)
	if err != nil || !strings.EqualFold(actual, a.Directory) {
		return unsupported
	}
	info, err := os.Stat(actual)
	if err != nil || !info.IsDir() {
		return unsupported
	}
	return nil
}

// Check the local Codex rollout header only. No prompts or model credentials
// leave the device. Unknown formats and ambiguous matches are unsupported.
func (a action) localSession(home string) error {
	var found bool
	err := filepath.WalkDir(filepath.Join(home, "sessions"), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !d.Type().IsRegular() || !strings.HasPrefix(d.Name(), "rollout-") || !strings.HasSuffix(d.Name(), "-"+a.Native+".jsonl") {
			return nil
		}
		if found {
			return unsupported
		}
		found = true
		name, err := windows.UTF16PtrFromString(path)
		if err != nil {
			return unsupported
		}
		handle, err := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
		if errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
			return busy
		}
		if err != nil {
			return unsupported
		}
		f := os.NewFile(uintptr(handle), path)
		defer f.Close()
		line := bufio.NewScanner(io.LimitReader(f, 1<<20))
		line.Buffer(nil, 1<<20)
		var meta struct {
			Type    string
			Payload struct{ ID, Cwd string }
		}
		if !line.Scan() || json.Unmarshal(line.Bytes(), &meta) != nil || meta.Type != "session_meta" || meta.Payload.ID != a.Native || meta.Payload.Cwd != a.Directory {
			return unsupported
		}
		return nil
	})
	if err != nil {
		return err
	}
	if !found {
		return unsupported
	}
	return nil
}

func actionFile(dir, id string) string {
	return filepath.Join(dir, fmt.Sprintf("resume-%x.bin", sha256.Sum256([]byte(id))))
}
func issueAction(dir string, a action) (string, error) {
	var nonce [32]byte
	rand.Read(nonce[:])
	a.ID = hex.EncodeToString(nonce[:])
	a.Expires = time.Now().Add(time.Minute)
	data, err := json.Marshal(a)
	if err != nil {
		return "", err
	}
	encrypted, err := protect(data, false)
	if err != nil {
		return "", err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	f, err := os.OpenFile(actionFile(dir, a.ID), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return "", err
	}
	_, err = f.Write(encrypted)
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		return "", unavailable
	}
	return uriPrefix + a.ID, nil
}
func takeAction(dir, uri string, now time.Time) (action, error) {
	id, ok := strings.CutPrefix(uri, uriPrefix)
	raw, err := hex.DecodeString(id)
	if !ok || len(id) != 64 || err != nil || hex.EncodeToString(raw) != id {
		return action{}, unavailable
	}
	file := actionFile(dir, id)
	// Opening for exclusive read and deletion is a single kernel operation.
	// Only the winner can read the action, even if it exits before returning.
	name, err := windows.UTF16PtrFromString(file)
	if err != nil {
		return action{}, unavailable
	}
	h, err := windows.CreateFile(name, windows.GENERIC_READ|windows.DELETE, 0, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_DELETE_ON_CLOSE|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return action{}, unavailable
	}
	f := os.NewFile(uintptr(h), file)
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 1<<20))
	if err != nil {
		return action{}, unavailable
	}
	plain, err := protect(data, true)
	var a action
	if err != nil || json.Unmarshal(plain, &a) != nil || a.ID != id || !now.Before(a.Expires) || a.Expires.After(now.Add(time.Minute)) {
		return action{}, unavailable
	}
	return a, nil
}

func writerLock(dir, native string) (func(), error) {
	path, err := windows.UTF16PtrFromString(filepath.Join(dir, fmt.Sprintf("writer-%x.lock", sha256.Sum256([]byte(native)))))
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(path, windows.GENERIC_WRITE, 0, nil, windows.OPEN_ALWAYS, windows.FILE_FLAG_DELETE_ON_CLOSE, 0)
	if err != nil {
		return nil, busy
	}
	return func() { windows.CloseHandle(h) }, nil
}

func registerURI() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	k, existing, err := registry.CreateKey(registry.CURRENT_USER, `Software\Classes\witchup-core`, registry.WRITE)
	if err != nil {
		return err
	}
	defer k.Close()
	if existing {
		return errors.New("existing URI handler preserved")
	}
	if err = k.SetStringValue("", "URL:Witchup Core"); err != nil {
		return err
	}
	if err = k.SetStringValue("URL Protocol", ""); err != nil {
		return err
	}
	command, _, err := registry.CreateKey(k, `shell\open\command`, registry.WRITE)
	if err != nil {
		return err
	}
	defer command.Close()
	return command.SetStringValue("", `"`+exe+`" open-uri "%1"`)
}

func (a action) command() *exec.Cmd {
	cmd := exec.Command(a.Binary, "--no-daemon", "resume", "--cd", a.Directory, a.Native)
	cmd.Dir = a.Directory
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd
}

const ticketPrefix = "witchup-core://ticket/"

func parseTicket(input string, count int) ([]uuid.UUID, error) {
	parts := strings.Split(input, "/")
	if len(parts) != count {
		return nil, invalid
	}
	ids := make([]uuid.UUID, count)
	for i, part := range parts {
		id, e := uuid.Parse(part)
		if e != nil || id == uuid.Nil || id.String() != part {
			return nil, invalid
		}
		ids[i] = id
	}
	return ids, nil
}

func ticketProfile(dir string, ids []uuid.UUID) (profile, error) {
	device := deviceDir(dir, ids[1])
	for _, root := range []string{device, dir} {
		for _, slot := range []string{filepath.Join(root, "Witchup", "projects", ids[0].String()), root} {
			p, err := threadProfile(slot, ids[3].String())
			if err == nil && p.Project == ids[0] {
				return p, nil
			}
		}
	}
	return profile{}, unsupported
}

func resumeCommand(args []string, dir, native string, w io.Writer) error {
	if len(args) == 1 && args[0] == "register-uri" {
		return registerURI()
	}
	local := os.Getenv("LOCALAPPDATA")
	if !filepath.IsAbs(local) || !filepath.IsAbs(dir) {
		return invalid
	}
	state := filepath.Join(local, "Witchup", "actions")
	var a action
	var err error
	open := args[0] == "open-uri"
	var ids []uuid.UUID
	var req remote.Request
	if len(args) == 2 && (open && strings.HasPrefix(args[1], ticketPrefix) || args[0] == "resume-ticket") {
		count := 4
		if open {
			count++
		}
		value := args[1]
		if open {
			value = strings.TrimPrefix(value, ticketPrefix)
		}
		ids, err = parseTicket(value, count)
		if err != nil {
			return err
		}
		if open {
			req.Launch = &ids[4]
		}
		native = ids[3].String()
	} else if open && len(args) == 2 {
		a, err = takeAction(state, args[1], time.Now())
		if err != nil {
			return err
		}
		native = a.Native
	} else if args[0] == "resume-link" && len(args) == 2 {
		native = args[1]
	} else if args[0] != "resume-link" || len(args) != 1 || native == "" {
		return invalid
	}
	var p profile
	if ids != nil {
		p, err = ticketProfile(dir, ids)
	} else {
		p, err = threadProfile(dir, native)
	}
	if err != nil || p.Native != native {
		return unsupported
	}
	current, err := p.call("resume-check", req)
	if err != nil {
		return err
	}
	exe, err := codexBinary()
	if err != nil {
		return err
	}
	if ids != nil {
		open = true
		a = action{Native: native, Directory: current.LocalPath, Binary: exe, Device: ids[1], Session: ids[2], Expires: time.Now().Add(time.Minute)}
	} else if !open {
		cwd, err := os.Getwd()
		if err != nil {
			return err
		}
		a = action{Native: native, Directory: cwd, Binary: exe, Device: current.Device, Session: current.Session}
	}
	if a.Binary != exe {
		return unsupported
	}
	if err = a.verify(current); err != nil {
		return err
	}
	home := os.Getenv("CODEX_HOME")
	if home == "" {
		user, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		home = filepath.Join(user, ".codex")
	}
	if !filepath.IsAbs(home) {
		return unsupported
	}
	if err = a.localSession(home); err != nil {
		return err
	}
	if !open {
		uri, err := issueAction(state, a)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(w, uri)
		return err
	}
	if err = os.MkdirAll(state, 0700); err != nil {
		return err
	}
	release, err := writerLock(state, native)
	if err != nil {
		return err
	}
	defer release()
	if !time.Now().Before(a.Expires) {
		return unavailable
	}
	return a.command().Run()
}
