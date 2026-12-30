package client

import "testing"

func TestRADIUSServerDeadTimeValidateAndCommand(t *testing.T) {
	setting := RADIUSServerDeadTime{Minutes: 1}
	if err := setting.Validate(); err != nil {
		t.Fatal(err)
	}
	if got, want := setting.Command(), "radius-server dead-time 1"; got != want {
		t.Fatalf("Command() = %q, want %q", got, want)
	}
	for _, minutes := range []int{0, 2, 255} {
		if err := (RADIUSServerDeadTime{Minutes: minutes}).Validate(); err == nil {
			t.Errorf("Validate(%d) succeeded", minutes)
		}
	}
}

func TestParseRADIUSServerDeadTime(t *testing.T) {
	for _, test := range []struct {
		name       string
		config     string
		configured bool
		wantError  bool
	}{
		{name: "absent"},
		{name: "exact", config: "radius-server dead-time 1\n", configured: true},
		{name: "unrelated setting", config: "radius-server timeout 2\n"},
		{name: "nested line", config: "router rip\n radius-server dead-time 1\n"},
		{name: "unsupported value", config: "radius-server dead-time 2\n", wantError: true},
		{name: "extra argument", config: "radius-server dead-time 1 foo\n", wantError: true},
		{name: "duplicate", config: "radius-server dead-time 1\nradius-server dead-time 1\n", wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			configured, err := parseRADIUSServerDeadTime(test.config)
			if (err != nil) != test.wantError {
				t.Fatalf("parse error = %v, wantError=%t", err, test.wantError)
			}
			if err == nil && configured != test.configured {
				t.Fatalf("configured = %t, want %t", configured, test.configured)
			}
		})
	}
}
