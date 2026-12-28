package client

import "testing"

func TestRIPInterfaceVersionValidateAndCommand(t *testing.T) {
	for _, test := range []struct {
		name    string
		setting RIPInterfaceVersion
		want    string
		wantErr bool
	}{
		{name: "send version 1", setting: RIPInterfaceVersion{Interface: "Vlan1", Direction: "send", Version: "1"}, want: "ip rip send version 1"},
		{name: "receive version 1", setting: RIPInterfaceVersion{Interface: "Vlan1", Direction: "receive", Version: "1"}, want: "ip rip receive version 1"},
		{name: "send version 1 compatible", setting: RIPInterfaceVersion{Interface: "Vlan1", Direction: "send", Version: "1-compatible"}, want: "ip rip send version 1-compatible"},
		{name: "send version 2", setting: RIPInterfaceVersion{Interface: "Vlan1", Direction: "send", Version: "2"}, want: "ip rip send version 2"},
		{name: "receive version 2", setting: RIPInterfaceVersion{Interface: "Vlan1", Direction: "receive", Version: "2"}, want: "ip rip receive version 2"},
		{name: "other interface", setting: RIPInterfaceVersion{Interface: "Vlan2", Direction: "send", Version: "1"}, wantErr: true},
		{name: "wrong interface casing", setting: RIPInterfaceVersion{Interface: "vlan1", Direction: "send", Version: "1"}, wantErr: true},
		{name: "unsupported direction", setting: RIPInterfaceVersion{Interface: "Vlan1", Direction: "both", Version: "1"}, wantErr: true},
		{name: "unsupported receive compatibility", setting: RIPInterfaceVersion{Interface: "Vlan1", Direction: "receive", Version: "1-compatible"}, wantErr: true},
		{name: "unsupported version", setting: RIPInterfaceVersion{Interface: "Vlan1", Direction: "send", Version: "3"}, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := test.setting.Validate()
			if (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %t", err, test.wantErr)
			}
			if test.wantErr {
				return
			}
			if got := test.setting.Command(); got != test.want {
				t.Fatalf("Command() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestParseRIPInterfaceVersion(t *testing.T) {
	for _, test := range []struct {
		name    string
		config  string
		setting RIPInterfaceVersion
		want    bool
		wantErr bool
	}{
		{name: "absent", config: "interface Vlan1\n!\n", setting: RIPInterfaceVersion{Interface: "Vlan1", Direction: "send", Version: "1"}},
		{name: "send v1 exact", config: "interface Vlan1\n ip rip send version 1\n!\n", setting: RIPInterfaceVersion{Interface: "Vlan1", Direction: "send", Version: "1"}, want: true},
		{name: "send compatible exact", config: "interface Vlan1\n ip rip send version 1-compatible\n!\n", setting: RIPInterfaceVersion{Interface: "Vlan1", Direction: "send", Version: "1-compatible"}, want: true},
		{name: "send v2 exact", config: "interface Vlan1\n ip rip send version 2\n!\n", setting: RIPInterfaceVersion{Interface: "Vlan1", Direction: "send", Version: "2"}, want: true},
		{name: "receive v2 exact", config: "interface Vlan1\n ip rip receive version 2\n!\n", setting: RIPInterfaceVersion{Interface: "Vlan1", Direction: "receive", Version: "2"}, want: true},
		{name: "different interface ignored", config: "interface Vlan2\n ip rip send version 1\n!\n", setting: RIPInterfaceVersion{Interface: "Vlan1", Direction: "send", Version: "1"}},
		{name: "other version rejected", config: "interface Vlan1\n ip rip send version 2\n!\n", setting: RIPInterfaceVersion{Interface: "Vlan1", Direction: "send", Version: "1"}, wantErr: true},
		{name: "duplicate rejected", config: "interface Vlan1\n ip rip send version 1\n ip rip send version 1\n!\n", setting: RIPInterfaceVersion{Interface: "Vlan1", Direction: "send", Version: "1"}, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseRIPInterfaceVersion(test.config, test.setting)
			if (err != nil) != test.wantErr || got != test.want {
				t.Fatalf("parseRIPInterfaceVersion() = %t, %v; want %t, wantErr %t", got, err, test.want, test.wantErr)
			}
		})
	}
}
