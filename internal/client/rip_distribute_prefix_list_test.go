package client

import "testing"

func TestRIPDistributePrefixListValidateAndCommand(t *testing.T) {
	for _, test := range []struct {
		name    string
		setting RIPDistributePrefixList
		command string
		wantErr bool
	}{
		{
			name:    "inbound",
			setting: RIPDistributePrefixList{PrefixList: "RIP_PREFIX", Direction: "in"},
			command: "distribute-list prefix RIP_PREFIX in",
		},
		{
			name:    "outbound",
			setting: RIPDistributePrefixList{PrefixList: "RIP_PREFIX", Direction: "out"},
			command: "distribute-list prefix RIP_PREFIX out",
		},
		{
			name:    "Vlan1 inbound",
			setting: RIPDistributePrefixList{PrefixList: "RIP_PREFIX", Direction: "in", Interface: "Vlan1"},
			command: "distribute-list prefix RIP_PREFIX in Vlan1",
		},
		{name: "empty prefix list", setting: RIPDistributePrefixList{Direction: "in"}, wantErr: true},
		{name: "invalid prefix list", setting: RIPDistributePrefixList{PrefixList: "bad name", Direction: "in"}, wantErr: true},
		{name: "invalid direction", setting: RIPDistributePrefixList{PrefixList: "RIP_PREFIX", Direction: "both"}, wantErr: true},
		{name: "unsupported interface", setting: RIPDistributePrefixList{PrefixList: "RIP_PREFIX", Direction: "in", Interface: "Ethernet1/0/5"}, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := test.setting.Validate()
			if (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %t", err, test.wantErr)
			}
			if !test.wantErr {
				if got := test.setting.Command(); got != test.command {
					t.Fatalf("Command() = %q, want %q", got, test.command)
				}
			}
		})
	}
}

func TestParseRIPDistributePrefixList(t *testing.T) {
	setting := RIPDistributePrefixList{PrefixList: "RIP_PREFIX", Direction: "in"}
	for _, test := range []struct {
		name    string
		lines   []string
		setting RIPDistributePrefixList
		want    bool
		wantErr bool
	}{
		{name: "absent", setting: setting},
		{name: "exact inbound", lines: []string{"distribute-list prefix RIP_PREFIX in"}, setting: setting, want: true},
		{name: "unrelated prefix list", lines: []string{"distribute-list prefix OTHER_PREFIX in"}, setting: setting},
		{name: "unrelated ACL reference", lines: []string{"distribute-list RIP_PREFIX in"}, setting: setting},
		{name: "opposite direction", lines: []string{"distribute-list prefix RIP_PREFIX out"}, setting: setting},
		{name: "both directions", lines: []string{"distribute-list prefix RIP_PREFIX in", "distribute-list prefix RIP_PREFIX out"}, setting: setting, want: true},
		{name: "interface-scoped same direction", lines: []string{"distribute-list prefix RIP_PREFIX in vlan 1"}, setting: setting, wantErr: true},
		{name: "malformed same-name reference", lines: []string{"distribute-list prefix RIP_PREFIX"}, setting: setting, wantErr: true},
		{name: "duplicate exact reference", lines: []string{"distribute-list prefix RIP_PREFIX in", "distribute-list prefix RIP_PREFIX in"}, setting: setting, wantErr: true},
		{name: "exact Vlan1 scoped reference", lines: []string{"distribute-list prefix RIP_PREFIX in Vlan1"}, setting: RIPDistributePrefixList{PrefixList: "RIP_PREFIX", Direction: "in", Interface: "Vlan1"}, want: true},
		{name: "process reference differs from scoped", lines: []string{"distribute-list prefix RIP_PREFIX in"}, setting: RIPDistributePrefixList{PrefixList: "RIP_PREFIX", Direction: "in", Interface: "Vlan1"}},
		{name: "other interface is rejected", lines: []string{"distribute-list prefix RIP_PREFIX in Ethernet1/0/5"}, setting: setting, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseRIPDistributePrefixList(test.lines, test.setting)
			if got != test.want || (err != nil) != test.wantErr {
				t.Fatalf("parseRIPDistributePrefixList() = (%t, %v), want (%t, error=%t)", got, err, test.want, test.wantErr)
			}
		})
	}
}
