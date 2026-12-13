package main

import (
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

func TestPackageHealth(t *testing.T) {
	var status atomic.Int32
	status.Store(http.StatusOK)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "example.com:9443" || r.URL.Path != "/api/v1/health/ready" || r.TLS.ServerName != "example.com" {
			t.Error("wrong readiness target")
		}
		w.WriteHeader(int(status.Load()))
	}))
	defer server.Close()
	cert := filepath.Join(t.TempDir(), "cert.pem")
	if err := os.WriteFile(cert, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("WITCHUP_OWNER_CERT", cert)
	t.Setenv("WITCHUP_CORE_ADDR", server.Listener.Addr().String())
	t.Setenv("WITCHUP_OWNER_ORIGIN", "https://example.com:9443")
	if err := ready(t.Context()); err != nil {
		t.Fatal(err)
	}
	status.Store(http.StatusServiceUnavailable)
	if ready(t.Context()) == nil {
		t.Fatal("unready database accepted")
	}
	t.Setenv("WITCHUP_CORE_ADDR", "0.0.0.0:29457")
	if ready(t.Context()) == nil {
		t.Fatal("non-loopback probe")
	}
}
