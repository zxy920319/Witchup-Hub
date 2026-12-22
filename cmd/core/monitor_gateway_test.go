package main

import (
	"context"
	"github.com/eclipse/paho.mqtt.golang/packets"
	"github.com/google/uuid"
	"io"
	"net"
	"testing"
	"time"
)

func TestLocalMonitorGateway(t *testing.T) {
	key := configureTestMonitor(t)
	g := monitorGateway{Topic: "host/main/state", Username: "fixture", Password: "local-only", host: "hub.example", key: key}
	grant := monitorForDevice(uuid.New(), uuid.New(), g.host)
	for _, topic := range []string{g.Topic, "host/+/state"} {
		desktop, client := net.Pipe()
		broker, server := net.Pipe()
		stop := time.Now().Add(4 * time.Second)
		desktop.SetDeadline(stop)
		broker.SetDeadline(stop)
		go func() {
			defer client.Close()
			g.handle(t.Context(), client, func(context.Context) (net.Conn, error) { return server, nil })
		}()
		c := packets.NewControlPacket(packets.Connect).(*packets.ConnectPacket)
		c.ProtocolVersion = 4
		c.ProtocolName = "MQTT"
		c.CleanSession = true
		c.UsernameFlag = true
		c.PasswordFlag = true
		c.Username = grant.Username
		c.Password = []byte(grant.Password)
		c.ClientIdentifier = "test"
		if c.Write(desktop) != nil {
			t.Fatal("connect")
		}
		received, err := packets.ReadPacket(broker)
		if err != nil {
			t.Fatal(err)
		}
		up := received.(*packets.ConnectPacket)
		if up.Username != g.Username || string(up.Password) != g.Password {
			t.Fatal("wrong upstream identity")
		}
		broker.Write([]byte{32, 2, 0, 0})
		if _, err := packets.ReadPacket(desktop); err != nil {
			t.Fatal(err)
		}
		sub := packets.NewControlPacket(packets.Subscribe).(*packets.SubscribePacket)
		sub.MessageID = 1
		sub.Topics = []string{topic}
		sub.Qoss = []byte{1}
		if sub.Write(desktop) != nil {
			t.Fatal("subscribe")
		}
		if topic == g.Topic {
			req, err := packets.ReadPacket(broker)
			if err != nil || req.(*packets.SubscribePacket).Topics[0] != topic {
				t.Fatal("not forwarded")
			}
			broker.Write([]byte{144, 3, 0, 1, 1})
		}
		ack, err := packets.ReadPacket(desktop)
		if err != nil || (ack.(*packets.SubackPacket).ReturnCodes[0] == 1) != (topic == g.Topic) {
			t.Fatal("wrong subscription result")
		}
		desktop.Write([]byte{48, 0})
		if _, err := broker.Read(make([]byte, 1)); err != io.EOF {
			t.Fatal("unexpected message to broker")
		}
		desktop.Close()
		broker.Close()
	}
}
