package client

import "testing"

func TestRIPNeighborValidateAndCommand(t *testing.T) {
	for _, test := range []struct {
		name    string
		address string
		want    string
		wantErr bool
	}{
		{name: "valid", address: "192.0.2.1", want: "neighbor 192.0.2.1"},
		{name: "IPv6", address: "2001:db8::1", wantErr: true},
		{name: "noncanonical", address: "192.000.002.001", wantErr: true},
		{name: "invalid", address: "not-an-address", wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			neighbor := RIPNeighbor{Address: test.address}
			if err := neighbor.Validate(); (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %t", err, test.wantErr)
			}
			if !test.wantErr && neighbor.Command() != test.want {
				t.Fatalf("Command() = %q, want %q", neighbor.Command(), test.want)
			}
		})
	}
}

func TestParseRIPNeighborConfig(t *testing.T) {
	for _, test := range []struct {
		name       string
		config     string
		address    string
		wantProc   bool
		wantConfig bool
		wantErr    bool
	}{
		{name: "absent", config: "!\n", address: "192.0.2.1"},
		{name: "empty", config: "router rip\n!\n", address: "192.0.2.1", wantProc: true},
		{name: "exact", config: "router rip\n neighbor 192.0.2.1\n!\n", address: "192.0.2.1", wantProc: true, wantConfig: true},
		{name: "different neighbor", config: "router rip\n neighbor 192.0.2.2\n!\n", address: "192.0.2.1", wantProc: true},
		{name: "other router ignored", config: "router ospf 1\n neighbor 192.0.2.1\n!\n", address: "192.0.2.1"},
		{name: "duplicate", config: "router rip\n neighbor 192.0.2.1\n neighbor 192.0.2.1\n!\n", address: "192.0.2.1", wantProc: true, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			processExists, lines := ripProcessLines(test.config)
			configured, err := parseRIPNeighbor(lines, test.address)
			if (err != nil) != test.wantErr || processExists != test.wantProc || configured != test.wantConfig {
				t.Fatalf("parsed process/configured/error = (%t, %t, %v), want (%t, %t, err=%t)", processExists, configured, err, test.wantProc, test.wantConfig, test.wantErr)
			}
		})
	}
}
