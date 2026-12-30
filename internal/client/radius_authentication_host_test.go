package client

import "testing"

func TestRADIUSAuthenticationHostValidateAndCommand(t *testing.T) {
	for _, test := range []struct {
		name    string
		address string
		wantErr bool
	}{
		{name: "IPv4", address: "192.0.2.1"},
		{name: "IPv6 is not lifecycle-verified", address: "2001:db8::1", wantErr: true},
		{name: "noncanonical IPv4", address: "192.000.002.001", wantErr: true},
		{name: "hostname", address: "radius.example", wantErr: true},
		{name: "invalid", address: "not-an-address", wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			host := RADIUSAuthenticationHost{Address: test.address}
			if err := host.Validate(); (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %t", err, test.wantErr)
			}
			if !test.wantErr && host.Command() != "radius-server authentication host "+test.address {
				t.Fatalf("Command() = %q", host.Command())
			}
		})
	}
}

func TestParseRADIUSAuthenticationHost(t *testing.T) {
	wanted := RADIUSAuthenticationHost{Address: "192.0.2.1"}
	for _, test := range []struct {
		name      string
		config    string
		want      bool
		wantError bool
	}{
		{name: "absent", config: "!\nend\n"},
		{name: "exact", config: "radius-server authentication host 192.0.2.1\nend\n", want: true},
		{name: "other address", config: "radius-server authentication host 192.0.2.2\nend\n"},
		{name: "different section", config: "router rip\n radius-server authentication host 192.0.2.1\n!\nend\n"},
		{name: "option is unsupported", config: "radius-server authentication host 192.0.2.1 port 1812\nend\n", wantError: true},
		{name: "secret-bearing options are unsupported", config: "radius-server authentication host 192.0.2.1 key 0 example\nend\n", wantError: true},
		{name: "duplicate", config: "radius-server authentication host 192.0.2.1\nradius-server authentication host 192.0.2.1\nend\n", wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseRADIUSAuthenticationHost(test.config, wanted)
			if (err != nil) != test.wantError {
				t.Fatalf("parse error = %v, wantError %t", err, test.wantError)
			}
			if err == nil && got != test.want {
				t.Fatalf("configured = %t, want %t", got, test.want)
			}
		})
	}
}
