package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	d "github.com/zxy920319/witchup/internal/desktop"
	"github.com/zxy920319/witchup/internal/remote"
)

// No Agent profile, native thread ID or Vault token is required or accepted.
// Pairing returns only a fingerprint for independent Owner confirmation.
func desktopCommand(args []string, dir string, in io.Reader, out io.Writer) error {
	if dir == "" || len(args) < 3 {
		return invalid
	}
	op := args[0]
	project, e := uuid.Parse(args[1])
	execution, bad := uuid.Parse(args[2])
	if e != nil || bad != nil || project == uuid.Nil || execution == uuid.Nil {
		return invalid
	}
	slot := filepath.Join(dir, "Witchup", "desktop", project.String(), execution.String()+".dpapi")
	if op == "init" {
		if len(args) != 4 && len(args) != 5 || !validOrigin(args[3]) {
			return invalid
		}
		var key [32]byte
		rand.Read(key[:])
		p := profile{Origin: args[3], Project: project, Native: execution.String(), Token: "wd1_" + hex.EncodeToString(key[:])}
		clear(key[:])
		if len(args) == 5 {
			p.Roots, e = os.ReadFile(args[4])
			if e != nil || len(p.Roots) == 0 || len(p.Roots) > 65536 {
				return invalid
			}
		}
		if _, e = p.httpsClient(); e != nil {
			return invalid
		}
		// Never replace an existing binding, even on parallel setup.
		if err := saveExclusive(slot, p); err != nil {
			return err
		}
		return json.NewEncoder(out).Encode(sha256.Sum256([]byte(p.Token)))
	}
	if op == "check-binding" || op == "disconnect" || op == "probe" {
		// This is a local comparison only. Device membership and the complete
		// target still require a matching authenticated offer from Hub.
		if len(args) != 4 || !validOrigin(args[3]) {
			return invalid
		}
		p, err := load(slot)
		if err != nil || p.Native != execution.String() || p.Project != project || p.Origin != args[3] || len(p.Token) != 68 || !strings.HasPrefix(p.Token, "wd1_") {
			return invalid
		}
		if _, err := hex.DecodeString(p.Token[4:]); err != nil {
			return invalid
		}
		if op == "disconnect" || op == "probe" {
			return p.desktopExchange(op, execution, in, out)
		}
		return json.NewEncoder(out).Encode(sha256.Sum256([]byte(p.Token)))
	}
	if len(args) != 3 {
		return invalid
	}
	switch op {
	case "offer", "poll", "receipt", "withdraw", "decline", "model-once", "apply-once":
	default:
		return invalid
	}
	p, err := load(slot)
	if err != nil || p.Native != execution.String() || p.Project != project || !strings.HasPrefix(p.Token, "wd1_") {
		return invalid
	}
	return p.desktopExchange(op, execution, in, out)
}

func (p profile) desktopExchange(op string, execution uuid.UUID, in io.Reader, out io.Writer) error {
	data, err := io.ReadAll(io.LimitReader(in, d.Limit+1))
	t, _, bad := d.Parse(op, data)
	if err != nil || bad != nil || uuid.UUID(t.Project) != p.Project || p.Project == uuid.Nil || !validOrigin(p.Origin) || p.Token == "" || p.Native == "" {
		return invalid
	}
	if execution != uuid.Nil && uuid.UUID(t.Execution) != execution {
		return invalid
	}
	client, err := p.httpsClient()
	if err != nil {
		return err
	}
	req, err := http.NewRequest("POST", p.Origin+d.Prefix+op, bytes.NewReader(data))
	if err != nil {
		return invalid
	}
	req.Header.Set("Authorization", "Bearer "+p.Token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", p.Origin)
	req.Header.Set("Witchup-Version", remote.Version)
	if execution == uuid.Nil {
		req.Header.Set("Witchup-Native", p.Native)
	}
	res, err := client.Do(req)
	if err != nil {
		return errors.New("desktop exchange unavailable, reconcile before retry")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return coreHTTPError(res.StatusCode)
	}
	if res.Header.Get("Witchup-Version") != remote.Version {
		return invalid
	}
	reply, err := io.ReadAll(io.LimitReader(res.Body, d.Limit+1))
	if err != nil {
		return invalid
	}
	var status d.Status
	switch op {
	case "offer":
		var g d.Grant
		if d.Decode(reply, &g) != nil || g.Offer.Target != t || !sameFrame(data, wireJSON(g.Offer)) {
			return invalid
		}
	case "poll":
		var req d.Request
		if d.Decode(reply, &status) != nil && (d.Decode(reply, &req) != nil || req.Grant.Offer.Target != t || !sameFrame(data, wireJSON(req.Grant))) {
			return invalid
		}
	case "probe":
		var ack struct {
			Bound d.Plan `json:"bound"`
		}
		if d.Decode(reply, &ack) != nil || !sameFrame(data, wireJSON(ack.Bound)) {
			return invalid
		}
		return json.NewEncoder(out).Encode(true)
	case "disconnect":
		var ack struct {
			Disconnected d.Plan `json:"disconnected"`
		}
		if d.Decode(reply, &ack) != nil || !sameFrame(data, wireJSON(ack.Disconnected)) {
			return invalid
		}
		return json.NewEncoder(out).Encode(true)
	case "apply-once":
		var grant d.ChangeReservation
		if d.Decode(reply, &grant) != nil || grant.Change.Commitment == (d.Hash{}) || !sameFrame(data, wireJSON(grant.Change)) {
			return invalid
		}
	case "model-once":
		var grant d.Reservation
		if d.Decode(reply, &grant) != nil || !sameFrame(data, wireJSON(grant.Reserved)) {
			return invalid
		}
	case "receipt":
		var receipt d.Receipt
		if d.Decode(reply, &receipt) != nil || !sameFrame(reply, data) {
			return invalid
		}
	default:
		if d.Decode(reply, &status) != nil {
			return invalid
		}
	}
	_, err = out.Write(reply)
	return err
}
func sameFrame(x, y []byte) bool {
	var a, b bytes.Buffer
	return json.Compact(&a, x) == nil && json.Compact(&b, y) == nil && bytes.Equal(a.Bytes(), b.Bytes())
}
func wireJSON(v any) []byte { raw, _ := json.Marshal(v); return raw }

func saveExclusive(slot string, p profile) error {
	if err := os.MkdirAll(filepath.Dir(slot), 0700); err != nil {
		return invalid
	}
	sealed, err := json.Marshal(p)
	if err != nil {
		return invalid
	}
	data, err := protect(sealed, false)
	clear(sealed)
	if err != nil {
		return invalid
	}
	f, err := os.OpenFile(slot, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return invalid
	}
	_, err = f.Write(data)
	if f.Close() != nil || err != nil {
		return invalid
	}
	return nil
}
