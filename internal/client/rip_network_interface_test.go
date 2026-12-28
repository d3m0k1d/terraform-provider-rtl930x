package client

import "testing"

func TestRIPNetworkInterfaceStatementValidateAndCommand(t *testing.T) {
	for _, test := range []struct {
		name    string
		iface   string
		wantErr bool
	}{
		{name: "Vlan1", iface: "Vlan1"},
		{name: "lowercase alias", iface: "vlan 1", wantErr: true},
		{name: "other VLAN", iface: "Vlan2", wantErr: true},
		{name: "empty", wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			statement := RIPNetworkInterfaceStatement{Interface: test.iface}
			if err := statement.Validate(); (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %t", err, test.wantErr)
			}
			if !test.wantErr && statement.Command() != "network Vlan1" {
				t.Fatalf("Command() = %q, want %q", statement.Command(), "network Vlan1")
			}
		})
	}
}

func TestParseRIPNetworkInterfaceStatement(t *testing.T) {
	for _, test := range []struct {
		name      string
		config    string
		wantProc  bool
		wantState bool
		wantErr   bool
	}{
		{name: "absent"},
		{name: "exact canonical", config: "router rip\n network Vlan1\n!\n", wantProc: true, wantState: true},
		{name: "different router", config: "router ospf 1\n network Vlan1\n!\n"},
		{name: "lowercase is not canonical readback", config: "router rip\n network vlan 1\n!\n", wantProc: true},
		{name: "duplicate", config: "router rip\n network Vlan1\n network Vlan1\n!\n", wantProc: true, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			processExists, configured, err := parseRIPNetworkConfig(test.config, "network Vlan1")
			if processExists != test.wantProc || configured != test.wantState || (err != nil) != test.wantErr {
				t.Fatalf("parseRIPNetworkConfig() = (%t, %t, %v), want (%t, %t, error=%t)", processExists, configured, err, test.wantProc, test.wantState, test.wantErr)
			}
		})
	}
}
