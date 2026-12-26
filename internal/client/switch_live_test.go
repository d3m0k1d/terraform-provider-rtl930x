package client

import (
	"os"
	"strconv"
	"testing"
	"time"
)

func TestSwitchListVLANsLive(t *testing.T) {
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
		Host:     os.Getenv("RTL930X_HOST"),
		Port:     uint16(port),
		Username: os.Getenv("RTL930X_USERNAME"),
		Password: os.Getenv("RTL930X_PASSWORD"),
		Timeout:  timeout,
	})
	defer c.Close()

	if err := c.Connect(); err != nil {
		t.Fatalf("connect: %v", err)
	}

	switchClient := c.Switch()
	raw, err := switchClient.ListVLANsRaw()
	if err != nil {
		t.Fatalf("show vlan: %v", err)
	}

	vlans := parseVLANOutput(raw)
	if len(vlans) == 0 {
		t.Fatalf("parsed no VLANs from output: %q", raw)
	}
	t.Logf("parsed VLANs: %+v", vlans)

	vlan, found, err := switchClient.VLANByID(1)
	if err != nil {
		t.Fatalf("show vlan id 1: %v", err)
	}
	if !found || vlan.ID != 1 {
		t.Fatalf("show vlan id 1 returned (%+v, %v); want VLAN 1", vlan, found)
	}
	_, found, err = switchClient.VLANByID(4093)
	if err != nil {
		t.Fatalf("show vlan id 4093: %v", err)
	}
	if found {
		t.Fatal("VLAN 4093 unexpectedly exists on the live switch")
	}
}
