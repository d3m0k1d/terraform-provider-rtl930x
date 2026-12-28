package client

import "testing"

func TestRIPPrefixListEntryValidateAndCommands(t *testing.T) {
	ge25, ge26, ge27, ge28, ge29, ge30, ge31, ge32, le24, le25, le26, le27, le28, le32, seq10, seq20 := 25, 26, 27, 28, 29, 30, 31, 32, 24, 25, 26, 27, 28, 32, 10, 20
	validCases := []struct {
		name     string
		entry    RIPPrefixListEntry
		command  string
		readback string
		inverse  string
	}{
		{
			name:     "permit",
			entry:    RIPPrefixListEntry{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24"},
			command:  "ip prefix-list OC_RIP_HELP permit 192.0.2.0/24",
			readback: "ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24",
			inverse:  "no ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24",
		},
		{
			name:     "deny",
			entry:    RIPPrefixListEntry{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Action: "deny"},
			command:  "ip prefix-list OC_RIP_HELP deny 192.0.2.0/24",
			readback: "ip prefix-list OC_RIP_HELP seq 5 deny 192.0.2.0/24",
			inverse:  "no ip prefix-list OC_RIP_HELP seq 5 deny 192.0.2.0/24",
		},
		{
			name:     "deny_ge_25",
			entry:    RIPPrefixListEntry{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Action: "deny", Ge: &ge25},
			command:  "ip prefix-list OC_RIP_HELP deny 192.0.2.0/24 ge 25",
			readback: "ip prefix-list OC_RIP_HELP seq 5 deny 192.0.2.0/24 ge 25",
			inverse:  "no ip prefix-list OC_RIP_HELP seq 5 deny 192.0.2.0/24 ge 25",
		},
		{
			name:     "deny_le_28",
			entry:    RIPPrefixListEntry{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Action: "deny", Le: &le28},
			command:  "ip prefix-list OC_RIP_HELP deny 192.0.2.0/24 le 28",
			readback: "ip prefix-list OC_RIP_HELP seq 5 deny 192.0.2.0/24 le 28",
			inverse:  "no ip prefix-list OC_RIP_HELP seq 5 deny 192.0.2.0/24 le 28",
		},
		{
			name:     "permit_ge_25",
			entry:    RIPPrefixListEntry{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Ge: &ge25},
			command:  "ip prefix-list OC_RIP_HELP permit 192.0.2.0/24 ge 25",
			readback: "ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24 ge 25",
			inverse:  "no ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24 ge 25",
		},
		{
			name:     "permit_ge_26",
			entry:    RIPPrefixListEntry{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Ge: &ge26},
			command:  "ip prefix-list OC_RIP_HELP permit 192.0.2.0/24 ge 26",
			readback: "ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24 ge 26",
			inverse:  "no ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24 ge 26",
		},
		{
			name:     "permit_ge_27",
			entry:    RIPPrefixListEntry{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Ge: &ge27},
			command:  "ip prefix-list OC_RIP_HELP permit 192.0.2.0/24 ge 27",
			readback: "ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24 ge 27",
			inverse:  "no ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24 ge 27",
		},
		{
			name:     "permit_ge_28",
			entry:    RIPPrefixListEntry{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Ge: &ge28},
			command:  "ip prefix-list OC_RIP_HELP permit 192.0.2.0/24 ge 28",
			readback: "ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24 ge 28",
			inverse:  "no ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24 ge 28",
		},
		{
			name:     "permit_ge_29",
			entry:    RIPPrefixListEntry{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Ge: &ge29},
			command:  "ip prefix-list OC_RIP_HELP permit 192.0.2.0/24 ge 29",
			readback: "ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24 ge 29",
			inverse:  "no ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24 ge 29",
		},
		{
			name:     "permit_ge_30",
			entry:    RIPPrefixListEntry{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Ge: &ge30},
			command:  "ip prefix-list OC_RIP_HELP permit 192.0.2.0/24 ge 30",
			readback: "ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24 ge 30",
			inverse:  "no ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24 ge 30",
		},
		{
			name:     "permit_ge_31",
			entry:    RIPPrefixListEntry{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Ge: &ge31},
			command:  "ip prefix-list OC_RIP_HELP permit 192.0.2.0/24 ge 31",
			readback: "ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24 ge 31",
			inverse:  "no ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24 ge 31",
		},
		{
			name:     "permit_ge_32",
			entry:    RIPPrefixListEntry{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Ge: &ge32},
			command:  "ip prefix-list OC_RIP_HELP permit 192.0.2.0/24 ge 32",
			readback: "ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24 ge 32",
			inverse:  "no ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24 ge 32",
		},
		{
			name:     "permit_le_24",
			entry:    RIPPrefixListEntry{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Le: &le24},
			command:  "ip prefix-list OC_RIP_HELP permit 192.0.2.0/24 le 24",
			readback: "ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24 le 24",
			inverse:  "no ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24 le 24",
		},
		{
			name:     "permit_le_25",
			entry:    RIPPrefixListEntry{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Le: &le25},
			command:  "ip prefix-list OC_RIP_HELP permit 192.0.2.0/24 le 25",
			readback: "ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24 le 25",
			inverse:  "no ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24 le 25",
		},
		{
			name:     "permit_le_26",
			entry:    RIPPrefixListEntry{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Le: &le26},
			command:  "ip prefix-list OC_RIP_HELP permit 192.0.2.0/24 le 26",
			readback: "ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24 le 26",
			inverse:  "no ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24 le 26",
		},
		{
			name:     "permit_le_27",
			entry:    RIPPrefixListEntry{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Le: &le27},
			command:  "ip prefix-list OC_RIP_HELP permit 192.0.2.0/24 le 27",
			readback: "ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24 le 27",
			inverse:  "no ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24 le 27",
		},
		{
			name:     "permit_le_28",
			entry:    RIPPrefixListEntry{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Le: &le28},
			command:  "ip prefix-list OC_RIP_HELP permit 192.0.2.0/24 le 28",
			readback: "ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24 le 28",
			inverse:  "no ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24 le 28",
		},
		{
			name:     "permit_le_32",
			entry:    RIPPrefixListEntry{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Le: &le32},
			command:  "ip prefix-list OC_RIP_HELP permit 192.0.2.0/24 le 32",
			readback: "ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24 le 32",
			inverse:  "no ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24 le 32",
		},
		{
			name:     "permit_ge_25_le_28",
			entry:    RIPPrefixListEntry{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Ge: &ge25, Le: &le28},
			command:  "ip prefix-list OC_RIP_HELP permit 192.0.2.0/24 ge 25 le 28",
			readback: "ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24 ge 25 le 28",
			inverse:  "no ip prefix-list OC_RIP_HELP seq 5 permit 192.0.2.0/24 ge 25 le 28",
		},
		{
			name:     "permit_explicit_sequence_10",
			entry:    RIPPrefixListEntry{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Sequence: &seq10},
			command:  "ip prefix-list OC_RIP_HELP seq 10 permit 192.0.2.0/24",
			readback: "ip prefix-list OC_RIP_HELP seq 10 permit 192.0.2.0/24",
			inverse:  "no ip prefix-list OC_RIP_HELP seq 10 permit 192.0.2.0/24",
		},
		{
			name:     "permit_explicit_sequence_20",
			entry:    RIPPrefixListEntry{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Sequence: &seq20},
			command:  "ip prefix-list OC_RIP_HELP seq 20 permit 192.0.2.0/24",
			readback: "ip prefix-list OC_RIP_HELP seq 20 permit 192.0.2.0/24",
			inverse:  "no ip prefix-list OC_RIP_HELP seq 20 permit 192.0.2.0/24",
		},
	}
	for _, test := range validCases {
		t.Run(test.name, func(t *testing.T) {
			if err := test.entry.Validate(); err != nil {
				t.Fatalf("Validate() error = %v", err)
			}
			if got := test.entry.Command(); got != test.command {
				t.Errorf("Command() = %q, want %q", got, test.command)
			}
			if got := test.entry.readbackCommand(); got != test.readback {
				t.Errorf("readbackCommand() = %q, want %q", got, test.readback)
			}
			if got := test.entry.inverseCommand(); got != test.inverse {
				t.Errorf("inverseCommand() = %q, want %q", got, test.inverse)
			}
		})
	}
	for _, entry := range []RIPPrefixListEntry{
		{Name: "", Prefix: "192.0.2.0/24"},
		{Name: "bad name", Prefix: "192.0.2.0/24"},
		{Name: "OC_RIP_HELP", Prefix: "192.0.2.1/24"},
		{Name: "OC_RIP_HELP", Prefix: "2001:db8::/32"},
		{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Action: "deny", Ge: &ge32},
		{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Action: "deny", Le: &le32},
		{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Action: "deny", Ge: &ge25, Le: &le28},
		{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Ge: &ge25, Le: &le32},
		{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Ge: &ge32, Le: &le28},
		{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Sequence: func() *int { v := 5; return &v }()},
		{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Sequence: func() *int { v := 11; return &v }()},
		{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Action: "deny", Sequence: &seq10},
		{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Ge: func() *int { v := 24; return &v }()},
		{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Ge: func() *int { v := 33; return &v }()},
		{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Le: func() *int { v := 23; return &v }()},
		{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24", Le: func() *int { v := 29; return &v }()},
		{Name: "OC_RIP_HELP", Prefix: "OC_RIP_HELP/24"},
		{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/25"},
		{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/25", Action: "deny"},
		{Name: "OTHER", Prefix: "198.51.100.0/24", Action: "deny"},
	} {
		if err := entry.Validate(); err == nil {
			t.Errorf("Validate(%+v) succeeded", entry)
		}
	}
}

func TestParseRIPPrefixListEntry(t *testing.T) {
	entry := RIPPrefixListEntry{Name: "OC_RIP_HELP", Prefix: "192.0.2.0/24"}
	ge25, ge26, ge27, ge28, ge29, ge30, ge31, ge32, le24, le25, le26, le27, le28, le32 := 25, 26, 27, 28, 29, 30, 31, 32, 24, 25, 26, 27, 28, 32
	for _, test := range []struct {
		name      string
		config    string
		setting   RIPPrefixListEntry
		want      bool
		wantError bool
	}{
		{name: "absent", setting: entry},
		{name: "exact", config: entry.readbackCommand(), setting: entry, want: true},
		{name: "deny", config: (RIPPrefixListEntry{Name: entry.Name, Prefix: entry.Prefix, Action: "deny"}).readbackCommand(), setting: RIPPrefixListEntry{Name: entry.Name, Prefix: entry.Prefix, Action: "deny"}, want: true},
		{name: "permit ge 25", config: (RIPPrefixListEntry{Name: entry.Name, Prefix: entry.Prefix, Ge: &ge25}).readbackCommand(), setting: RIPPrefixListEntry{Name: entry.Name, Prefix: entry.Prefix, Ge: &ge25}, want: true},
		{name: "permit ge 26", config: (RIPPrefixListEntry{Name: entry.Name, Prefix: entry.Prefix, Ge: &ge26}).readbackCommand(), setting: RIPPrefixListEntry{Name: entry.Name, Prefix: entry.Prefix, Ge: &ge26}, want: true},
		{name: "permit ge 27", config: (RIPPrefixListEntry{Name: entry.Name, Prefix: entry.Prefix, Ge: &ge27}).readbackCommand(), setting: RIPPrefixListEntry{Name: entry.Name, Prefix: entry.Prefix, Ge: &ge27}, want: true},
		{name: "permit ge 28", config: (RIPPrefixListEntry{Name: entry.Name, Prefix: entry.Prefix, Ge: &ge28}).readbackCommand(), setting: RIPPrefixListEntry{Name: entry.Name, Prefix: entry.Prefix, Ge: &ge28}, want: true},
		{name: "permit ge 29", config: (RIPPrefixListEntry{Name: entry.Name, Prefix: entry.Prefix, Ge: &ge29}).readbackCommand(), setting: RIPPrefixListEntry{Name: entry.Name, Prefix: entry.Prefix, Ge: &ge29}, want: true},
		{name: "permit ge 30", config: (RIPPrefixListEntry{Name: entry.Name, Prefix: entry.Prefix, Ge: &ge30}).readbackCommand(), setting: RIPPrefixListEntry{Name: entry.Name, Prefix: entry.Prefix, Ge: &ge30}, want: true},
		{name: "permit ge 31", config: (RIPPrefixListEntry{Name: entry.Name, Prefix: entry.Prefix, Ge: &ge31}).readbackCommand(), setting: RIPPrefixListEntry{Name: entry.Name, Prefix: entry.Prefix, Ge: &ge31}, want: true},
		{name: "permit ge 32", config: (RIPPrefixListEntry{Name: entry.Name, Prefix: entry.Prefix, Ge: &ge32}).readbackCommand(), setting: RIPPrefixListEntry{Name: entry.Name, Prefix: entry.Prefix, Ge: &ge32}, want: true},
		{name: "permit le 24", config: (RIPPrefixListEntry{Name: entry.Name, Prefix: entry.Prefix, Le: &le24}).readbackCommand(), setting: RIPPrefixListEntry{Name: entry.Name, Prefix: entry.Prefix, Le: &le24}, want: true},
		{name: "permit le 25", config: (RIPPrefixListEntry{Name: entry.Name, Prefix: entry.Prefix, Le: &le25}).readbackCommand(), setting: RIPPrefixListEntry{Name: entry.Name, Prefix: entry.Prefix, Le: &le25}, want: true},
		{name: "permit le 26", config: (RIPPrefixListEntry{Name: entry.Name, Prefix: entry.Prefix, Le: &le26}).readbackCommand(), setting: RIPPrefixListEntry{Name: entry.Name, Prefix: entry.Prefix, Le: &le26}, want: true},
		{name: "permit le 27", config: (RIPPrefixListEntry{Name: entry.Name, Prefix: entry.Prefix, Le: &le27}).readbackCommand(), setting: RIPPrefixListEntry{Name: entry.Name, Prefix: entry.Prefix, Le: &le27}, want: true},
		{name: "permit le 28", config: (RIPPrefixListEntry{Name: entry.Name, Prefix: entry.Prefix, Le: &le28}).readbackCommand(), setting: RIPPrefixListEntry{Name: entry.Name, Prefix: entry.Prefix, Le: &le28}, want: true},
		{name: "permit le 32", config: (RIPPrefixListEntry{Name: entry.Name, Prefix: entry.Prefix, Le: &le32}).readbackCommand(), setting: RIPPrefixListEntry{Name: entry.Name, Prefix: entry.Prefix, Le: &le32}, want: true},
		{name: "other list", config: "ip prefix-list OTHER seq 5 permit 192.0.2.0/24", setting: entry},
		{name: "other prefix", config: "ip prefix-list OC_RIP_HELP seq 5 permit 198.51.100.0/24", setting: entry, wantError: true},
		{name: "duplicate", config: entry.readbackCommand() + "\n" + entry.readbackCommand(), setting: entry, wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseRIPPrefixListEntry(test.config, test.setting)
			if (err != nil) != test.wantError {
				t.Fatalf("parse error = %v, wantError=%t", err, test.wantError)
			}
			if err == nil && got != test.want {
				t.Fatalf("configured = %t, want %t", got, test.want)
			}
		})
	}
}
