package client

import "testing"

func TestRADIUSServerRetransmitValidateAndCommand(t *testing.T) {
	if err := (RADIUSServerRetransmit{Count: 2}).Validate(); err != nil {
		t.Fatal(err)
	}
	if got, want := (RADIUSServerRetransmit{Count: 2}).Command(), "radius-server retransmit 2"; got != want {
		t.Fatalf("Command() = %q, want %q", got, want)
	}
	for _, count := range []int{-1, 0, 1, 3, 100} {
		if err := (RADIUSServerRetransmit{Count: count}).Validate(); err == nil {
			t.Errorf("Validate(%d) succeeded", count)
		}
	}
}

func TestParseRADIUSServerRetransmit(t *testing.T) {
	for _, test := range []struct {
		name       string
		config     string
		configured bool
		wantError  bool
	}{
		{name: "absent"},
		{name: "exact", config: "radius-server retransmit 2\n", configured: true},
		{name: "other radius setting", config: "radius-server timeout 2\n"},
		{name: "nested line", config: "interface Ethernet 1/0/5\n radius-server retransmit 2\n"},
		{name: "other count", config: "radius-server retransmit 3\n", wantError: true},
		{name: "extra arguments", config: "radius-server retransmit 2 extra\n", wantError: true},
		{name: "duplicate", config: "radius-server retransmit 2\nradius-server retransmit 2\n", wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			configured, err := parseRADIUSServerRetransmit(test.config)
			if (err != nil) != test.wantError {
				t.Fatalf("parse error = %v, wantError=%t", err, test.wantError)
			}
			if err == nil && configured != test.configured {
				t.Fatalf("configured = %t, want %t", configured, test.configured)
			}
		})
	}
}
