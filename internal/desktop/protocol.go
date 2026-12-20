// Package desktop defines the v1 native Desktop wire format. Fixed-size
// identifiers use the same byte order and JSON representation as the Rust gate.
package desktop

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
)

type ID = [16]byte
type Hash = [32]byte

const Prefix = "/remote/v1/desktop/"
const Limit = 8192

var Denied = errors.New("desktop request denied")

// The wire is canonical struct JSON. Comparing after round trip rejects
// duplicate, case-aliased, missing and extra fields and padded byte arrays.
func Decode(raw []byte, dst any) error {
	var compact bytes.Buffer
	if len(raw) > Limit || json.Compact(&compact, raw) != nil || json.Unmarshal(raw, dst) != nil {
		return Denied
	}
	b, err := json.Marshal(dst)
	if err != nil || !bytes.Equal(b, compact.Bytes()) {
		return Denied
	}
	return nil
}

type Target struct {
	Workspace ID    `json:"workspace"`
	Project   ID    `json:"project"`
	Device    ID    `json:"device"`
	Operator  ID    `json:"operator"`
	Ticket    ID    `json:"ticket"`
	Execution ID    `json:"execution"`
	Snapshot  ID    `json:"snapshot"`
	Revision  int64 `json:"revision"`
}
type Plan struct {
	Target     Target `json:"target"`
	Capability string `json:"capability"`
	Request    ID     `json:"request"`
	Approval   ID     `json:"approval"`
	Worktree   Hash   `json:"worktree"`
	Baseline   Hash   `json:"baseline"`
	Input      Hash   `json:"input"`
}

func (p Plan) Valid() bool {
	t := p.Target
	for _, id := range []ID{t.Workspace, t.Project, t.Device, t.Operator, t.Execution, t.Ticket, t.Snapshot, p.Request, p.Approval} {
		if id == (ID{}) {
			return false
		}
	}
	return t.Revision > 0 && (p.Capability == "dsh_proposal" || p.Capability == "codex_proposal" || p.Capability == "codex_filter_change" || p.NativeCheck()) && p.Worktree != (Hash{}) && p.Baseline != (Hash{}) && p.Input != (Hash{})
}

// A separately approved, no-write capability. Legacy proposals cannot select native execution.
func (p Plan) NativeCheck() bool {
	return p.Capability == "codex_native_check" || p.Capability == "dsh_native_check" || p.Capability == "agy_native_check" || p.Capability == "dsh_api_check" || p.TextTask()
}

func (p Plan) TextTask() bool {
	return p.Capability == "codex_text" || p.Capability == "agy_text" || p.Capability == "dsh_api_text"
}

type Pair struct {
	Plan     Plan `json:"plan"`
	Verifier Hash `json:"verifier"`
}
type Offer struct {
	Version    uint8           `json:"version"`
	Target     Target          `json:"target"`
	Challenge  ID              `json:"challenge"`
	Capability json.RawMessage `json:"capability"`
}
type Grant struct {
	Offer   Offer `json:"offer"`
	Lease   ID    `json:"lease"`
	Epoch   int64 `json:"epoch"`
	Issued  int64 `json:"issued"`
	Expires int64 `json:"expires"`
}
type Request struct {
	Grant    Grant `json:"grant"`
	Request  ID    `json:"request"`
	Approval ID    `json:"approval"`
	Worktree Hash  `json:"worktree"`
	Baseline Hash  `json:"baseline"`
	Input    Hash  `json:"input"`
}

// Reservation only confirms consumption of one slot for this exact plan.
type Reservation struct {
	Reserved Request `json:"reserved"`
}
type Change struct {
	Request    Request `json:"request"`
	Commitment Hash    `json:"commitment"`
}
type ChangeReservation struct {
	Change Change `json:"change"`
}
type Receipt struct {
	Target      Target `json:"target"`
	Lease       ID     `json:"lease"`
	Epoch       int64  `json:"epoch"`
	SourceEpoch int64  `json:"source_epoch"`
	SourceLease ID     `json:"source_lease"`
	Request     ID     `json:"request"`
	Seq         int64  `json:"seq"`
	Event       string `json:"event"`
	Commitment  *Hash  `json:"commitment,omitempty"`
}
type Status struct {
	Phase           string `json:"phase"`
	Epoch           int64  `json:"epoch"`
	Sequence        int64  `json:"sequence"`
	Available       bool   `json:"available"`
	CancelRequested bool   `json:"cancel_requested"`
}

func (r Request) Digest() Hash {
	raw, err := json.Marshal(r)
	if err != nil {
		panic("invalid stored request")
	}
	return sha256.Sum256(raw)
}
func Recovery(h Hash) []byte {
	b, _ := json.Marshal(map[string]map[string]Hash{"reconcile": {"original": h}})
	return b
}
