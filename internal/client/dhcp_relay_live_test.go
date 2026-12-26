package client

import (
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestDHCPRelayInformationLive(t *testing.T) {
	if os.Getenv("RTL930X_LIVE_TEST") != "1" {
		t.Skip("set RTL930X_LIVE_TEST=1 to connect to a real switch")
	}
	port, err := strconv.ParseUint(os.Getenv("RTL930X_PORT"), 10, 16)
	if err != nil {
		t.Fatalf("parse port: %v", err)
	}
	timeout, err := time.ParseDuration(os.Getenv("RTL930X_TIMEOUT"))
	if err != nil {
		t.Fatalf("parse timeout: %v", err)
	}
	c := New(Config{
		Host: os.Getenv("RTL930X_HOST"), Port: uint16(port),
		Username: os.Getenv("RTL930X_USERNAME"), Password: os.Getenv("RTL930X_PASSWORD"),
		Timeout: timeout,
	})
	if err := c.Connect(); err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer c.Close()
	status, err := c.Switch().DHCPRelayInformation()
	if err != nil {
		t.Fatalf("read DHCP relay information: %v", err)
	}
	t.Logf("DHCP option 82 status: server=%t relay=%t", status.ServerOptionEnabled, status.RelayOptionEnabled)
}

func TestSetDHCPRelayOption82Live(t *testing.T) {
	if os.Getenv("RTL930X_LIVE_DHCP_RELAY_MUTATION") != "1" {
		t.Skip("set RTL930X_LIVE_DHCP_RELAY_MUTATION=1 for the guarded Option 82 live test")
	}
	port, err := strconv.ParseUint(os.Getenv("RTL930X_PORT"), 10, 16)
	if err != nil {
		t.Fatalf("parse port: %v", err)
	}
	timeout, err := time.ParseDuration(os.Getenv("RTL930X_TIMEOUT"))
	if err != nil {
		t.Fatalf("parse timeout: %v", err)
	}
	c := New(Config{
		Host: os.Getenv("RTL930X_HOST"), Port: uint16(port),
		Username: os.Getenv("RTL930X_USERNAME"), Password: os.Getenv("RTL930X_PASSWORD"),
		Timeout: timeout,
	})
	if err := c.Connect(); err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer c.Close()

	switchClient := c.Switch()
	raw, err := switchClient.Execute("show running-config | include dhcp")
	if err != nil {
		t.Fatalf("read DHCP configuration: %v", err)
	}
	status, err := switchClient.DHCPRelayInformation()
	if err != nil {
		t.Fatalf("read DHCP relay information: %v", err)
	}
	if strings.TrimSpace(raw) != "" || status.ServerOptionEnabled || status.RelayOptionEnabled {
		t.Skipf("refusing live mutation: DHCP config=%q, server option 82=%t, relay option 82=%t", strings.TrimSpace(raw), status.ServerOptionEnabled, status.RelayOptionEnabled)
	}
	defer func() {
		if err := switchClient.SetDHCPRelayOption82(false); err != nil {
			t.Errorf("restore relay Option 82 to disabled: %v", err)
		}
	}()
	if err := switchClient.SetDHCPRelayOption82(true); err != nil {
		t.Fatalf("enable relay Option 82: %v", err)
	}
	status, err = switchClient.DHCPRelayInformation()
	if err != nil || !status.RelayOptionEnabled || status.ServerOptionEnabled {
		t.Fatalf("status after enable = %+v, error %v", status, err)
	}
	if err := switchClient.SetDHCPRelayOption82(false); err != nil {
		t.Fatalf("disable relay Option 82: %v", err)
	}
	status, err = switchClient.DHCPRelayInformation()
	if err != nil || status.RelayOptionEnabled || status.ServerOptionEnabled {
		t.Fatalf("status after disable = %+v, error %v", status, err)
	}
}
