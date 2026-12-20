package main

import (
	"bytes"
	"encoding/json"
	"encoding/pem"
	"github.com/google/uuid"
	d "github.com/zxy920319/witchup/internal/desktop"
	"github.com/zxy920319/witchup/internal/remote"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDesktopChangeEcho(t *testing.T) {
	project, execution := uuid.New(), uuid.New()
	target := d.Target{Project: project, Execution: execution}
	change := d.Change{Request: d.Request{Grant: d.Grant{Offer: d.Offer{Target: target, Capability: json.RawMessage(`"codex_filter_change"`)}}, Baseline: d.Hash{5}}, Commitment: d.Hash{8}}
	for _, mode := range []string{"same", "changed", "zero", "old"} {
		func() {
			s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				data, err := io.ReadAll(r.Body)
				if err != nil || !sameFrame(wireJSON(change), data) || r.URL.Path != d.Prefix+"apply-once" {
					t.Error("wrong change request")
				}
				w.Header().Set("Witchup-Version", remote.Version)
				echo := change
				switch mode {
				case "old":
					json.NewEncoder(w).Encode(map[string]any{"change": change.Request})
					return
				case "zero":
					echo.Commitment = d.Hash{}
				case "changed":
					echo.Commitment[0]++
				}
				json.NewEncoder(w).Encode(d.ChangeReservation{Change: echo})
			}))
			defer s.Close()
			p := profile{Origin: s.URL, Project: project, Native: execution.String(), Token: "fixture", Roots: pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: s.Certificate().Raw})}
			var out bytes.Buffer
			err := p.desktopExchange("apply-once", execution, bytes.NewReader(wireJSON(change)), &out)
			if (err == nil) != (mode == "same") || (err != nil && out.Len() != 0) {
				t.Fatal(mode, err)
			}
		}()
	}
}
