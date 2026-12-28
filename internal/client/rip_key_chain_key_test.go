package client

import (
	"strconv"
	"testing"
)

func TestRIPKeyChainKeyValidateAndCommands(t *testing.T) {
	for _, test := range []struct {
		name    string
		setting RIPKeyChainKey
		wantErr bool
	}{
		{name: "minimum", setting: RIPKeyChainKey{KeyChain: "RIP_KEYS", KeyID: 0}},
		{name: "maximum", setting: RIPKeyChainKey{KeyChain: "RIP_KEYS", KeyID: 2147483647}},
		{name: "empty name", setting: RIPKeyChainKey{KeyID: 1}, wantErr: true},
		{name: "invalid name", setting: RIPKeyChainKey{KeyChain: "bad name", KeyID: 1}, wantErr: true},
		{name: "negative ID", setting: RIPKeyChainKey{KeyChain: "RIP_KEYS", KeyID: -1}, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := test.setting.Validate(); (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %t", err, test.wantErr)
			}
			if test.wantErr {
				return
			}
			if got := test.setting.KeyChainCommand(); got != "key chain RIP_KEYS" {
				t.Fatalf("KeyChainCommand() = %q", got)
			}
			if got, want := test.setting.KeyCommand(), "key "+strconv.Itoa(test.setting.KeyID); got != want {
				t.Fatalf("KeyCommand() = %q, want %q", got, want)
			}
		})
	}
}

func TestParseRIPKeyChainKey(t *testing.T) {
	setting := RIPKeyChainKey{KeyChain: "RIP_KEYS", KeyID: 1}
	for _, test := range []struct {
		name      string
		config    string
		wantChain bool
		wantKey   bool
		wantErr   bool
	}{
		{name: "absent"},
		{name: "empty chain", config: "key chain RIP_KEYS\n!\n", wantChain: true},
		{name: "exact empty key", config: "key chain RIP_KEYS\n key 1\n!\n", wantChain: true, wantKey: true},
		{name: "other chain", config: "key chain OTHER\n key 1\n!\n"},
		{name: "unexpected key without exposing line", config: "key chain RIP_KEYS\n key 2\n!\n", wantErr: true},
		{name: "unknown chain command", config: "key chain RIP_KEYS\n key-string REDACTED\n!\n", wantErr: true},
		{name: "duplicate key", config: "key chain RIP_KEYS\n key 1\n key 1\n!\n", wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			gotChain, gotKey, err := parseRIPKeyChainKey(test.config, setting)
			if (err != nil) != test.wantErr {
				t.Fatalf("parse error = %v, wantErr %t", err, test.wantErr)
			}
			if test.wantErr {
				return
			}
			if gotChain != test.wantChain || gotKey != test.wantKey {
				t.Fatalf("parse = (%t, %t), want (%t, %t)", gotChain, gotKey, test.wantChain, test.wantKey)
			}
		})
	}
}
