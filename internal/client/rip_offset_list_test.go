package client

import "testing"

func TestRIPOffsetListValidateAndCommand(t *testing.T) {
	for _, test := range []struct {
		name    string
		setting RIPOffsetList
		command string
		wantErr bool
	}{
		{name: "inbound", setting: RIPOffsetList{AccessList: "RIP_FILTER", Direction: "in", Metric: 7}, command: "offset-list RIP_FILTER in 7"},
		{name: "outbound", setting: RIPOffsetList{AccessList: "RIP_FILTER", Direction: "out", Metric: 7}, command: "offset-list RIP_FILTER out 7"},
		{name: "lower metric boundary", setting: RIPOffsetList{AccessList: "RIP_FILTER", Direction: "in", Metric: 0}, command: "offset-list RIP_FILTER in 0"},
		{name: "upper metric boundary", setting: RIPOffsetList{AccessList: "RIP_FILTER", Direction: "out", Metric: 16}, command: "offset-list RIP_FILTER out 16"},
		{name: "Vlan1 scope", setting: RIPOffsetList{AccessList: "RIP_FILTER", Direction: "in", Metric: 7, Interface: "Vlan1"}, command: "offset-list RIP_FILTER in 7 Vlan1"},
		{name: "empty ACL", setting: RIPOffsetList{Direction: "in"}, wantErr: true},
		{name: "invalid ACL", setting: RIPOffsetList{AccessList: "bad name", Direction: "in", Metric: 7}, wantErr: true},
		{name: "reserved prefix", setting: RIPOffsetList{AccessList: "prefix", Direction: "in", Metric: 7}, wantErr: true},
		{name: "invalid direction", setting: RIPOffsetList{AccessList: "RIP_FILTER", Direction: "both", Metric: 7}, wantErr: true},
		{name: "metric below range", setting: RIPOffsetList{AccessList: "RIP_FILTER", Direction: "in", Metric: -1}, wantErr: true},
		{name: "metric above range", setting: RIPOffsetList{AccessList: "RIP_FILTER", Direction: "out", Metric: 17}, wantErr: true},
		{name: "unsupported interface", setting: RIPOffsetList{AccessList: "RIP_FILTER", Direction: "in", Metric: 7, Interface: "Ethernet1/0/5"}, wantErr: true},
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

func TestParseRIPOffsetList(t *testing.T) {
	setting := RIPOffsetList{AccessList: "RIP_FILTER", Direction: "in", Metric: 7}
	for _, test := range []struct {
		name    string
		lines   []string
		want    bool
		wantErr bool
	}{
		{name: "absent"},
		{name: "exact inbound", lines: []string{"offset-list RIP_FILTER in 7"}, want: true},
		{name: "other ACL ignored", lines: []string{"offset-list OTHER in 7"}},
		{name: "other direction ignored", lines: []string{"offset-list RIP_FILTER out 7"}},
		{name: "both directions", lines: []string{"offset-list RIP_FILTER in 7", "offset-list RIP_FILTER out 7"}, want: true},
		{name: "different metric rejected", lines: []string{"offset-list RIP_FILTER in 8"}, wantErr: true},
		{name: "interface form rejected", lines: []string{"offset-list RIP_FILTER in 7 vlan 1"}, wantErr: true},
		{name: "malformed same ACL rejected", lines: []string{"offset-list RIP_FILTER"}, wantErr: true},
		{name: "duplicate exact form rejected", lines: []string{"offset-list RIP_FILTER in 7", "offset-list RIP_FILTER in 7"}, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseRIPOffsetList(test.lines, setting)
			if got != test.want || (err != nil) != test.wantErr {
				t.Fatalf("parseRIPOffsetList() = (%t, %v), want (%t, error=%t)", got, err, test.want, test.wantErr)
			}
		})
	}
}

func TestParseRIPOffsetListVlan1(t *testing.T) {
	setting := RIPOffsetList{AccessList: "RIP_FILTER", Direction: "in", Metric: 7, Interface: "Vlan1"}
	for _, test := range []struct {
		name    string
		lines   []string
		want    bool
		wantErr bool
	}{
		{name: "exact Vlan1 interface form", lines: []string{"offset-list RIP_FILTER in 7 Vlan1"}, want: true},
		{name: "process scope ignored", lines: []string{"offset-list RIP_FILTER in 7"}},
		{name: "different Vlan1 metric rejected", lines: []string{"offset-list RIP_FILTER in 8 Vlan1"}, wantErr: true},
		{name: "unsupported interface spelling rejected", lines: []string{"offset-list RIP_FILTER in 7 vlan 1"}, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseRIPOffsetList(test.lines, setting)
			if got != test.want || (err != nil) != test.wantErr {
				t.Fatalf("parseRIPOffsetList() = (%t, %v), want (%t, error=%t)", got, err, test.want, test.wantErr)
			}
		})
	}
}
