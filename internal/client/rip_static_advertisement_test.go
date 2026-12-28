package client

import "testing"

func TestRIPStaticAdvertisementValidateAndCommand(t *testing.T) {
	for _, test := range []struct {
		name    string
		prefix  string
		command string
		wantErr bool
	}{
		{name: "canonical prefix", prefix: "192.0.2.0/24", command: "route 192.0.2.0/24"},
		{name: "host prefix", prefix: "192.0.2.1/32", command: "route 192.0.2.1/32"},
		{name: "IPv6", prefix: "2001:db8::/32", wantErr: true},
		{name: "noncanonical", prefix: "192.0.2.1/24", wantErr: true},
		{name: "missing length", prefix: "192.0.2.0", wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			setting := RIPStaticAdvertisement{Prefix: test.prefix}
			if err := setting.Validate(); (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %t", err, test.wantErr)
			}
			if !test.wantErr && setting.Command() != test.command {
				t.Fatalf("Command() = %q, want %q", setting.Command(), test.command)
			}
		})
	}
}

func TestParseRIPStaticAdvertisement(t *testing.T) {
	setting := RIPStaticAdvertisement{Prefix: "192.0.2.0/24"}
	for _, test := range []struct {
		name    string
		lines   []string
		want    bool
		wantErr bool
	}{
		{name: "absent"},
		{name: "exact", lines: []string{"route 192.0.2.0/24"}, want: true},
		{name: "other prefix", lines: []string{"route 198.51.100.0/24"}},
		{name: "unsupported options", lines: []string{"route 192.0.2.0/24 other"}, wantErr: true},
		{name: "duplicate", lines: []string{"route 192.0.2.0/24", "route 192.0.2.0/24"}, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseRIPStaticAdvertisement(test.lines, setting)
			if got != test.want || (err != nil) != test.wantErr {
				t.Fatalf("parseRIPStaticAdvertisement() = (%t, %v), want (%t, error=%t)", got, err, test.want, test.wantErr)
			}
		})
	}
}
