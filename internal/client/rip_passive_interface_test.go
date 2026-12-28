package client

import "testing"

func TestRIPPassiveInterfaceValidateAndCommand(t *testing.T) {
	for _, test := range []struct {
		name      string
		iface     string
		wantError bool
	}{
		{name: "tested VLAN", iface: "Vlan1"},
		{name: "other VLAN not yet verified", iface: "Vlan2", wantError: true},
		{name: "noncanonical", iface: "vlan 1", wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			passive := RIPPassiveInterface{Interface: test.iface}
			if err := passive.Validate(); (err != nil) != test.wantError {
				t.Fatalf("Validate() error = %v, wantError %t", err, test.wantError)
			}
			if !test.wantError && passive.Command() != "passive-interface vlan 1" {
				t.Fatalf("Command() = %q, want exact tested command", passive.Command())
			}
		})
	}
}

func TestParseRIPPassiveInterface(t *testing.T) {
	for _, test := range []struct {
		name      string
		lines     []string
		wantSet   bool
		wantError bool
	}{
		{name: "absent"},
		{name: "exact canonical readback", lines: []string{"passive-interface Vlan1"}, wantSet: true},
		{name: "different interface", lines: []string{"passive-interface Vlan2"}},
		{name: "duplicate", lines: []string{"passive-interface Vlan1", "passive-interface Vlan1"}, wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			configured, err := parseRIPPassiveInterface(test.lines, "Vlan1")
			if (err != nil) != test.wantError || configured != test.wantSet {
				t.Fatalf("parseRIPPassiveInterface() = (%t, %v), want (%t, wantError=%t)", configured, err, test.wantSet, test.wantError)
			}
		})
	}
}
