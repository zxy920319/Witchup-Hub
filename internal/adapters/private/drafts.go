// Package private stores native owner drafts in a trusted, private profile directory.
package private

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"

	"github.com/zxy920319/WuMode-Hub/internal/core/authority"
	"github.com/zxy920319/WuMode-Hub/internal/core/recovery"
)

// DraftFile has a single writer per profile. Directory is server configuration.
type DraftFile struct {
	Directory string
	mu        sync.Mutex
}

var ErrDraftChanged = errors.New("draft store changed during save")

func (d *DraftFile) readCurrent() ([]byte, error) {
	name := filepath.Join(d.Directory, "drafts.json")
	info, err := os.Lstat(name)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > recovery.DraftLimit {
		return nil, recovery.ErrInvalid
	}
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return nil, recovery.ErrInvalid
	}
	raw, err := io.ReadAll(io.LimitReader(f, recovery.DraftLimit+1))
	if err != nil {
		return nil, err
	}
	return raw, nil
}

func (d *DraftFile) load(a recovery.Access) (map[string]string, []byte, error) {
	if _, err := a.Owner(); err != nil {
		return nil, nil, err
	}
	raw, err := d.readCurrent()
	if err != nil {
		return nil, nil, err
	}
	if raw == nil {
		return map[string]string{}, nil, nil
	}
	entries, err := recovery.RestoreDrafts(a, raw)
	return entries, raw, err
}

func (d *DraftFile) Load(a recovery.Access) (map[string]string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	entries, _, err := d.load(a)
	return entries, err
}

// Set deletes on nil. Recheck the single-writer profile immediately before publication.
func (d *DraftFile) Set(a recovery.Access, key string, value *string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !recovery.ValidDraftKey(key) {
		return recovery.ErrInvalid
	}
	owner, err := a.Owner()
	if err != nil {
		return err
	}
	// Pin every identity refresh to this owner, even if a different
	// authenticated profile becomes current during the save.
	bound := a
	bound.Current = func() authority.Identity {
		id := a.Current()
		if id.ActorID != owner {
			return authority.Identity{}
		}
		return id
	}
	entries, previous, err := d.load(bound)
	if err != nil {
		return err
	}
	if value == nil {
		delete(entries, key)
	} else {
		entries[key] = *value
	}
	raw, err := recovery.EncodeDrafts(bound, entries)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(d.Directory, "draft-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(raw); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	current, err := a.Owner()
	if err != nil || current != owner {
		return recovery.ErrDenied
	}
	name := filepath.Join(d.Directory, "drafts.json")
	if previous == nil {
		// Atomic create without replacing a file that appeared during the save.
		err := os.Link(f.Name(), name)
		if errors.Is(err, os.ErrExist) {
			return ErrDraftChanged
		}
		return err
	}
	latest, err := d.readCurrent()
	if err != nil {
		return err
	}
	if !bytes.Equal(previous, latest) {
		return ErrDraftChanged
	}
	return os.Rename(f.Name(), name)
}
