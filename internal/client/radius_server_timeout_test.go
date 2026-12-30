package client

import "testing"

func TestRADIUSServerTimeoutValidateAndCommand(t *testing.T) {
	setting := RADIUSServerTimeout{Seconds: 2}
	if err := setting.Validate(); err != nil {
		t.Fatal(err)
	}
	if got, want := setting.Command(), "radius-server timeout 2"; got != want {
		t.Fatalf("Command() = %q, want %q", got, want)
	}
	for _, seconds := range []int{0, 1, 3, 1000} {
		if err := (RADIUSServerTimeout{Seconds: seconds}).Validate(); err == nil {
			t.Errorf("Validate(%d) succeeded", seconds)
		}
	}
}

func TestParseRADIUSServerTimeout(t *testing.T) {
	for _, test := range []struct {
		name       string
		config     string
		configured bool
		wantError  bool
	}{
		{name: "absent", config: "!\n"},
		{name: "exact", config: "radius-server timeout 2\n", configured: true},
		{name: "unrelated RADIUS setting", config: "radius-server retransmit 3\n"},
		{name: "nested line", config: "router rip\n radius-server timeout 2\n!\n"},
		{name: "other value is not managed", config: "radius-server timeout 3\n", wantError: true},
		{name: "extra option", config: "radius-server timeout 2 extra\n", wantError: true},
		{name: "duplicate", config: "radius-server timeout 2\nradius-server timeout 2\n", wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			configured, err := parseRADIUSServerTimeout(test.config)
			if (err != nil) != test.wantError {
				t.Fatalf("parse error = %v, wantError=%t", err, test.wantError)
			}
			if err == nil && configured != test.configured {
				t.Fatalf("configured = %t, want %t", configured, test.configured)
			}
		})
	}
}
