package client

import "testing"

func TestRIPDistributeListValidateAndCommand(t *testing.T) {
	for _, test := range []struct {
		name    string
		setting RIPDistributeList
		command string
		wantErr bool
	}{
		{name: "inbound", setting: RIPDistributeList{AccessList: "RIP_FILTER", Direction: "in"}, command: "distribute-list RIP_FILTER in"},
		{name: "outbound", setting: RIPDistributeList{AccessList: "RIP_FILTER", Direction: "out"}, command: "distribute-list RIP_FILTER out"},
		{name: "Vlan1 inbound", setting: RIPDistributeList{AccessList: "RIP_FILTER", Direction: "in", Interface: "Vlan1"}, command: "distribute-list RIP_FILTER in Vlan1"},
		{name: "Vlan1 outbound", setting: RIPDistributeList{AccessList: "RIP_FILTER", Direction: "out", Interface: "Vlan1"}, command: "distribute-list RIP_FILTER out Vlan1"},
		{name: "empty ACL", setting: RIPDistributeList{Direction: "in"}, wantErr: true},
		{name: "invalid ACL", setting: RIPDistributeList{AccessList: "bad name", Direction: "in"}, wantErr: true},
		{name: "reserved prefix branch", setting: RIPDistributeList{AccessList: "prefix", Direction: "in"}, wantErr: true},
		{name: "invalid direction", setting: RIPDistributeList{AccessList: "RIP_FILTER", Direction: "both"}, wantErr: true},
		{name: "other interface", setting: RIPDistributeList{AccessList: "RIP_FILTER", Direction: "in", Interface: "Vlan2"}, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := test.setting.Validate(); (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %t", err, test.wantErr)
			}
			if !test.wantErr && test.setting.Command() != test.command {
				t.Fatalf("Command() = %q, want %q", test.setting.Command(), test.command)
			}
		})
	}
}

func TestParseRIPDistributeList(t *testing.T) {
	setting := RIPDistributeList{AccessList: "RIP_FILTER", Direction: "in"}
	for _, test := range []struct {
		name    string
		lines   []string
		want    bool
		wantErr bool
	}{
		{name: "absent"},
		{name: "exact inbound", lines: []string{"distribute-list RIP_FILTER in"}, want: true},
		{name: "other ACL ignored", lines: []string{"distribute-list OTHER in"}},
		{name: "other direction ignored", lines: []string{"distribute-list RIP_FILTER out"}},
		{name: "both directions", lines: []string{"distribute-list RIP_FILTER in", "distribute-list RIP_FILTER out"}, want: true},
		{name: "opposite direction Vlan1 ignored", lines: []string{"distribute-list RIP_FILTER out Vlan1"}},
		{name: "same direction Vlan1 form rejected for process owner", lines: []string{"distribute-list RIP_FILTER in Vlan1"}, wantErr: true},
		{name: "malformed same ACL rejected", lines: []string{"distribute-list RIP_FILTER"}, wantErr: true},
		{name: "duplicate exact form rejected", lines: []string{"distribute-list RIP_FILTER in", "distribute-list RIP_FILTER in"}, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseRIPDistributeList(test.lines, setting)
			if got != test.want || (err != nil) != test.wantErr {
				t.Fatalf("parseRIPDistributeList() = (%t, %v), want (%t, error=%t)", got, err, test.want, test.wantErr)
			}
		})
	}
}

func TestParseRIPDistributeListVlan1(t *testing.T) {
	setting := RIPDistributeList{AccessList: "RIP_FILTER", Direction: "in", Interface: "Vlan1"}
	for _, test := range []struct {
		name    string
		lines   []string
		want    bool
		wantErr bool
	}{
		{name: "absent"},
		{name: "exact inbound", lines: []string{"distribute-list RIP_FILTER in Vlan1"}, want: true},
		{name: "other direction", lines: []string{"distribute-list RIP_FILTER out Vlan1"}},
		{name: "opposite process direction ignored", lines: []string{"distribute-list RIP_FILTER out"}},
		{name: "process-level same direction rejected", lines: []string{"distribute-list RIP_FILTER in"}, wantErr: true},
		{name: "other interface rejected", lines: []string{"distribute-list RIP_FILTER in Vlan2"}, wantErr: true},
		{name: "lowercase interface readback rejected", lines: []string{"distribute-list RIP_FILTER in vlan 1"}, wantErr: true},
		{name: "malformed interface form rejected", lines: []string{"distribute-list RIP_FILTER in Vlan1 extra"}, wantErr: true},
		{name: "duplicate exact form rejected", lines: []string{"distribute-list RIP_FILTER in Vlan1", "distribute-list RIP_FILTER in Vlan1"}, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseRIPDistributeList(test.lines, setting)
			if got != test.want || (err != nil) != test.wantErr {
				t.Fatalf("parseRIPDistributeList() = (%t, %v), want (%t, error=%t)", got, err, test.want, test.wantErr)
			}
		})
	}
}
