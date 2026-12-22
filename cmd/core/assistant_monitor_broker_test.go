package main

import (
	"crypto/x509"
	"encoding/binary"
	"encoding/pem"
	"github.com/google/uuid"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMonitorBroker(t *testing.T) {
	if os.Getenv("WI_MONITOR_BROKER_TEST") != "1" {
		t.Skip("requires local Docker with EMQX")
	}
	key := configureTestMonitor(t)
	dir := t.TempDir()
	public, _ := x509.MarshalPKIXPublicKey(&key.PublicKey)
	file := filepath.Join(dir, "monitor.pem")
	if err := os.WriteFile(file, pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: public}), 0644); err != nil {
		t.Fatal(err)
	}
	docker := func(args ...string) string {
		out, err := exec.Command("docker", args...).CombinedOutput()
		if err != nil {
			t.Fatalf("docker %s: %s", args[0], out)
		}
		return strings.TrimSpace(string(out))
	}
	id := docker("run", "--rm", "-d", "-p", "127.0.0.1::1883", "-v", file+":/opt/emqx/etc/monitor.pem:ro",
		"-e", "EMQX_AUTHENTICATION__1__MECHANISM=jwt", "-e", "EMQX_AUTHENTICATION__1__USE_JWKS=false",
		"-e", "EMQX_AUTHENTICATION__1__ALGORITHM=public-key", "-e", "EMQX_AUTHENTICATION__1__PUBLIC_KEY=/opt/emqx/etc/monitor.pem",
		"-e", "EMQX_AUTHENTICATION__1__FROM=password", "-e", "EMQX_AUTHORIZATION__DENY_ACTION=ignore", "emqx/emqx:5.8.8")
	defer exec.Command("docker", "stop", id).Run()
	addr := docker("port", id, "1883/tcp")
	var conn net.Conn
	for range 40 {
		var err error
		conn, err = net.DialTimeout("tcp", addr, time.Second)
		if err == nil {
			conn.Close()
			time.Sleep(8 * time.Second)
			break
		}
		time.Sleep(time.Second)
	}
	grant := monitorForDevice(uuid.New(), uuid.New(), "hub.example")
	if grant == nil {
		t.Fatal("no grant")
	}
	field := func(s string) []byte { return append(binary.BigEndian.AppendUint16(nil, uint16(len(s))), s...) }
	open := func(pwd string) net.Conn {
		c, err := net.DialTimeout("tcp", addr, 3*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		c.SetDeadline(time.Now().Add(5 * time.Second))
		body := append(field("MQTT"), 4, 194, 0, 30)
		body = append(body, field("monitor-test")...)
		body = append(body, field(grant.Username)...)
		body = append(body, field(pwd)...)
		head := []byte{16}
		for n := len(body); ; n /= 128 {
			if n < 128 {
				head = append(head, byte(n))
				break
			}
			head = append(head, 128+byte(n%128))
		}
		c.Write(append(head, body...))
		return c
	}
	ack := make([]byte, 4)
	c := open(grant.Password)
	defer c.Close()
	if _, err := io.ReadFull(c, ack); err != nil || ack[0] != 32 || ack[3] != 0 {
		t.Fatalf("connection %v %v", ack, err)
	}
	for i, topic := range []string{grant.Topic, "host/other/state", "host/+/state"} {
		sub := append([]byte{0, byte(i + 1)}, field(topic)...)
		sub = append(sub, 1)
		c.Write(append([]byte{130, byte(len(sub))}, sub...))
		reply := make([]byte, 5)
		if _, err := io.ReadFull(c, reply); err != nil || reply[0] != 144 || (reply[4] < 128) != (i == 0) {
			t.Fatalf("subscription %d %v %v", i, reply, err)
		}
	}
	c.Close()
	invalid := open("invalid")
	defer invalid.Close()
	if _, err := io.ReadFull(invalid, ack); err == nil && ack[3] == 0 {
		t.Fatal("invalid credentials accepted")
	}
}
