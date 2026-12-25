package core

import (
	"fmt"
	"net"
	"net/netip"
	"strconv"
)

// Address returns a loopback TCP address for the development Core.
func Address(value string) (string, error) {
	if value == "" {
		return "127.0.0.1:8080", nil
	}
	host, portText, err := net.SplitHostPort(value)
	if err != nil {
		return "", fmt.Errorf("WUMODE_CORE_ADDR must be a loopback IP and port")
	}
	ip, err := netip.ParseAddr(host)
	if err != nil || !ip.IsLoopback() || ip.Zone() != "" {
		return "", fmt.Errorf("WUMODE_CORE_ADDR must use a loopback IP")
	}
	port, err := strconv.ParseUint(portText, 10, 16)
	if err != nil {
		return "", fmt.Errorf("WUMODE_CORE_ADDR must use a numeric port from 0 to 65535")
	}
	return net.JoinHostPort(ip.String(), strconv.FormatUint(port, 10)), nil
}
