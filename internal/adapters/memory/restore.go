package memory

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"sync"
	"time"

	"github.com/zxy920319/WuMode-Hub/internal/core/recovery"
)

// RestoreTarget is an isolated M1 target, bound to one empty owner workspace.
// Historical records remain inert. There are no live session, credential,
// lease, grant, delivery or execution stores in this adapter.
type RestoreTarget struct {
	mu               sync.Mutex
	workspace, owner string
	key, hash        string
	report           recovery.Report
	history, state   []byte
}

func NewRestoreTarget(workspace, owner string) *RestoreTarget {
	return &RestoreTarget{workspace: workspace, owner: owner}
}
func (t *RestoreTarget) Empty(workspace, owner string) (bool, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if workspace != t.workspace || owner != t.owner {
		return false, recovery.ErrDenied
	}
	return t.history == nil, nil
}

// Restore consumes a fully validated schema-2 bundle from Transfer.Apply.
func (t *RestoreTarget) Restore(workspace, owner, key, hash string, data []byte) (recovery.Report, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if workspace != t.workspace || owner != t.owner || owner == "" || key == "" {
		return recovery.Report{}, recovery.ErrDenied
	}
	if fmt.Sprintf("%x", sha256.Sum256(data)) != hash {
		return recovery.Report{}, recovery.ErrChecksum
	}
	if t.history != nil {
		if t.key != key {
			return recovery.Report{}, recovery.ErrNotEmpty
		}
		if t.hash != hash {
			return recovery.Report{}, recovery.ErrConflict
		}
		return t.report, nil
	}
	state, r, err := transform(data, workspace, owner, time.Now())
	if err != nil {
		return recovery.Report{}, err
	}
	t.state = state
	t.history = bytes.Clone(data)
	t.key, t.hash, t.report = key, hash, r
	return r, nil
}

// History returns a copy of the original evidence for owner inspection.
// It is never used as a source of active bindings or executable commands.
func (t *RestoreTarget) History(a recovery.Access) ([]byte, error) {
	owner, err := a.Owner()
	if err != nil || owner != t.owner || a.Workspace != t.workspace {
		return nil, recovery.ErrDenied
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	return bytes.Clone(t.history), nil
}

// Restored returns the post-import workspace view, separate from the source bundle.
func (t *RestoreTarget) Restored(a recovery.Access) ([]byte, error) {
	owner, err := a.Owner()
	if err != nil || owner != t.owner || a.Workspace != t.workspace {
		return nil, recovery.ErrDenied
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	return bytes.Clone(t.state), nil
}
