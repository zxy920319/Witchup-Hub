package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"github.com/zxy920319/WuMode-Hub/internal/core"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type tailnetOwner struct {
	id     uint64
	client *http.Client
}

func newTailnetOwner(raw string) (*tailnetOwner, error) {
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 || strconv.FormatUint(id, 10) != raw {
		return nil, errors.New("invalid Tailscale owner ID")
	}
	tr := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", "/var/run/tailscale/tailscaled.sock")
	}}
	return &tailnetOwner{id, &http.Client{Transport: tr, Timeout: 2 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

// Only the kernel peer of a connection received on tailscale0 is eligible.
// Never infer an identity from forwarded headers, a subnet route or a cookie.
func (t *tailnetOwner) allows(r *http.Request) bool {
	peer, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil || peer.Addr().Zone() != "" {
		return false
	}
	ip := peer.Addr().Unmap()
	if !netip.MustParsePrefix("100.64.0.0/10").Contains(ip) && !netip.MustParsePrefix("fd7a:115c:a1e0::/48").Contains(ip) {
		return false
	}
	req, err := http.NewRequestWithContext(r.Context(), "GET", "http://local-tailscaled.sock/localapi/v0/whois?addr="+url.QueryEscape(netip.AddrPortFrom(ip, peer.Port()).String()), nil)
	if err != nil {
		return false
	}
	res, err := t.client.Do(req)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	var info struct {
		Node struct {
			User      uint64
			Tags      []string
			Expired   bool
			Addresses []netip.Prefix
		}
		UserProfile struct{ ID uint64 }
	}
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&info) != nil || info.Node.Expired || len(info.Node.Tags) != 0 || info.Node.User != t.id || info.UserProfile.ID != t.id {
		return false
	}
	for _, p := range info.Node.Addresses {
		if p.IsSingleIP() && p.Addr() == ip {
			return true
		}
	}
	return false
}

func (s *ownerServer) serveTailnet(ctx context.Context, local net.Listener, pair tls.Certificate, raw string) error {
	t, err := newTailnetOwner(raw)
	if err != nil {
		return err
	}
	_, port, err := net.SplitHostPort(s.host)
	if err != nil {
		port = "443"
	}
	ln, err := listenTailnet(ctx, ":"+port)
	if err != nil {
		return err
	}
	defer ln.Close()
	s.tailnet = t
	cfg := &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{pair}}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	s.monitor = startMonitorGateway(ctx, s.host, t, cfg)
	done := make(chan error, 2)
	// The loopback socket is for Compose health checks only.
	go func() { done <- serve(ctx, tls.NewListener(local, cfg), core.Handler(s.store.Pool)) }()
	go func() { done <- serve(ctx, tls.NewListener(ln, cfg), s) }()
	first := <-done
	cancel()
	return errors.Join(first, <-done)
}

func (s *ownerServer) tailnetPage() []byte {
	before, rest, found := strings.Cut(string(ownerHTML), "<form hidden id=\"login\"")
	_, after, end := strings.Cut(rest, "</form>")
	if !found || !end {
		return nil
	}
	return []byte(before + after)
}
