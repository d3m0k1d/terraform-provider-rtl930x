package client

import (
	"errors"
	"strings"
	"testing"
)

func TestRIPInterfaceOptionValidateAndCommand(t *testing.T) {
	for _, test := range []struct {
		name    string
		option  RIPInterfaceOption
		command string
		wantErr bool
	}{
		{name: "send packets disabled", option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionSendPacketDisabled}, command: "no ip rip send-packet"},
		{name: "receive packets disabled", option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionReceivePacketDisabled}, command: "no ip rip receive-packet"},
		{name: "split horizon disabled", option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionSplitHorizonDisabled}, command: "no ip rip split-horizon"},
		{name: "cisco-compatible authentication", option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionCiscoCompatibleAuth}, command: "ip rip authentication cisco-compatible"},
		{name: "MD5 authentication mode", option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionAuthenticationMD5}, command: "ip rip authentication mode md5"},
		{name: "text authentication mode", option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionAuthenticationText}, command: "ip rip authentication mode text"},
		{name: "authentication string at maximum length", option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionAuthenticationString, Value: "t123456789012345"}, command: "ip rip authentication string t123456789012345"},
		{name: "key-chain selector", option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionAuthenticationKeyChain, Value: "OC_RIP_HELP"}, command: "ip rip authentication key-chain OC_RIP_HELP"},
		{name: "aggregate address", option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionAggregateAddress, Prefix: "192.0.2.0/24"}, command: "ip rip aggregate-address 192.0.2.0/24"},
		{name: "aggregate /25", option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionAggregateAddress, Prefix: "192.0.2.0/25"}, command: "ip rip aggregate-address 192.0.2.0/25"},
		{name: "aggregate /23", option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionAggregateAddress, Prefix: "192.0.2.0/23"}, command: "ip rip aggregate-address 192.0.2.0/23"},
		{name: "aggregate /26", option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionAggregateAddress, Prefix: "192.0.2.0/26"}, command: "ip rip aggregate-address 192.0.2.0/26"},
		{name: "aggregate /30", option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionAggregateAddress, Prefix: "192.0.2.0/30"}, command: "ip rip aggregate-address 192.0.2.0/30"},
		{name: "wrong interface", option: RIPInterfaceOption{Interface: "Vlan2", Option: RIPInterfaceOptionSendPacketDisabled}, wantErr: true},
		{name: "unknown option", option: RIPInterfaceOption{Interface: "Vlan1", Option: "authentication-key"}, wantErr: true},
		{name: "prefix on option without prefix", option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionCiscoCompatibleAuth, Prefix: "192.0.2.0/24"}, wantErr: true},
		{name: "authentication string missing", option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionAuthenticationString}, wantErr: true},
		{name: "authentication string too long", option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionAuthenticationString, Value: "t1234567890123456"}, wantErr: true},
		{name: "authentication string with whitespace", option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionAuthenticationString, Value: "a b"}, wantErr: true},
		{name: "key-chain name missing", option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionAuthenticationKeyChain}, wantErr: true},
		{name: "invalid key-chain name", option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionAuthenticationKeyChain, Value: "bad name"}, wantErr: true},
		{name: "aggregate missing prefix", option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionAggregateAddress}, wantErr: true},
		{name: "aggregate noncanonical prefix", option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionAggregateAddress, Prefix: "192.0.2.1/24"}, wantErr: true},
		{name: "aggregate /29 not tested", option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionAggregateAddress, Prefix: "192.0.2.0/29"}, wantErr: true},
		{name: "aggregate /32 rejected by firmware", option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionAggregateAddress, Prefix: "192.0.2.1/32"}, wantErr: true},
		{name: "aggregate /0 rejected by firmware", option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionAggregateAddress, Prefix: "0.0.0.0/0"}, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := test.option.Validate()
			if (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v; wantErr %t", err, test.wantErr)
			}
			if err == nil && test.option.Command() != test.command {
				t.Fatalf("Command() = %q; want %q", test.option.Command(), test.command)
			}
		})
	}
}

func TestParseRIPInterfaceOption(t *testing.T) {
	tests := []struct {
		name    string
		lines   []string
		option  RIPInterfaceOption
		want    bool
		wantErr bool
	}{
		{name: "absent", option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionSendPacketDisabled}},
		{name: "send packets disabled", lines: []string{"no ip rip send-packet"}, option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionSendPacketDisabled}, want: true},
		{name: "send packets enabled form is unsupported", lines: []string{"ip rip send-packet"}, option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionSendPacketDisabled}, wantErr: true},
		{name: "split horizon poisoned form unsupported", lines: []string{"ip rip split-horizon poisoned"}, option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionSplitHorizonDisabled}, wantErr: true},
		{name: "other authentication form rejected without exposing it", lines: []string{"ip rip authentication key-chain private"}, option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionCiscoCompatibleAuth}, wantErr: true},
		{name: "exact MD5 authentication mode", lines: []string{"ip rip authentication mode md5"}, option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionAuthenticationMD5}, want: true},
		{name: "text authentication conflicts with MD5 state", lines: []string{"ip rip authentication mode md5"}, option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionAuthenticationText}, wantErr: true},
		{name: "exact authentication string", lines: []string{"ip rip authentication string t123456789012345"}, option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionAuthenticationString, Value: "t123456789012345"}, want: true},
		{name: "exact key-chain selector", lines: []string{"ip rip authentication key-chain OC_RIP_HELP"}, option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionAuthenticationKeyChain, Value: "OC_RIP_HELP"}, want: true},
		{name: "different key-chain conflicts", lines: []string{"ip rip authentication key-chain OTHER"}, option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionAuthenticationKeyChain, Value: "OC_RIP_HELP"}, wantErr: true},
		{name: "different authentication string conflicts", lines: []string{"ip rip authentication string different"}, option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionAuthenticationString, Value: "t123456789012345"}, wantErr: true},
		{name: "authentication mode conflicts with string", lines: []string{"ip rip authentication mode md5"}, option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionAuthenticationString, Value: "t123456789012345"}, wantErr: true},
		{name: "aggregate exact", lines: []string{"ip rip aggregate-address 192.0.2.0/24"}, option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionAggregateAddress, Prefix: "192.0.2.0/24"}, want: true},
		{name: "different aggregate is independent", lines: []string{"ip rip aggregate-address 198.51.100.0/24"}, option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionAggregateAddress, Prefix: "192.0.2.0/24"}},
		{name: "duplicate rejected", lines: []string{"no ip rip receive-packet", "no ip rip receive-packet"}, option: RIPInterfaceOption{Interface: "Vlan1", Option: RIPInterfaceOptionReceivePacketDisabled}, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseRIPInterfaceOption(test.lines, test.option)
			if (err != nil) != test.wantErr || got != test.want {
				t.Fatalf("parseRIPInterfaceOption() = %t, %v; want %t, wantErr %t", got, err, test.want, test.wantErr)
			}
		})
	}
}

func TestParseRIPInterfaceAuthenticationString(t *testing.T) {
	for _, test := range []struct {
		name      string
		lines     []string
		wantSet   bool
		wantError bool
		wantValue bool
	}{
		{name: "absent"},
		{name: "exact value", lines: []string{"ip rip authentication string t123456789012345"}, wantSet: true, wantValue: true},
		{name: "duplicate", lines: []string{"ip rip authentication string t123456789012345", "ip rip authentication string t123456789012345"}, wantError: true},
		{name: "different auth form", lines: []string{"ip rip authentication mode md5"}, wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			value, configured, err := parseRIPInterfaceAuthenticationString(test.lines)
			if (err != nil) != test.wantError || configured != test.wantSet {
				t.Fatalf("parseRIPInterfaceAuthenticationString() configured=%t err=%v; want configured=%t wantError=%t", configured, err, test.wantSet, test.wantError)
			}
			if !test.wantError && (value != "") != test.wantValue {
				t.Fatal("parseRIPInterfaceAuthenticationString() value presence mismatch")
			}
		})
	}
}

func TestRIPInterfaceAuthenticationStringInverse(t *testing.T) {
	option := RIPInterfaceOption{
		Interface: "Vlan1",
		Option:    RIPInterfaceOptionAuthenticationString,
		Value:     "t123456789012345",
	}
	if got := option.inverse(); got != "no ip rip authentication string" {
		t.Fatalf("authentication-string inverse differs from expected command")
	}
}

func TestRIPInterfaceAuthenticationStringConfigureErrorRedactsValue(t *testing.T) {
	secret := "synthetic-secret"
	err := ripInterfaceOptionConfigureError(
		RIPInterfaceOption{Option: RIPInterfaceOptionAuthenticationString, Value: secret},
		errors.New("command failed: ip rip authentication string "+secret),
	)
	if err == nil || strings.Contains(err.Error(), secret) {
		t.Fatal("authentication-string configure error exposed the supplied value")
	}
}

func TestRIPVLAN1InterfaceLines(t *testing.T) {
	config := `interface Vlan2
 ip rip send-packet
!
interface Vlan1
 no ip rip send-packet
 ip rip authentication cisco-compatible
!
`
	want := []string{"no ip rip send-packet", "ip rip authentication cisco-compatible"}
	got := ripVLAN1InterfaceLines(config)
	if len(got) != len(want) {
		t.Fatalf("ripVLAN1InterfaceLines() = %v; want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("ripVLAN1InterfaceLines() = %v; want %v", got, want)
		}
	}
}
