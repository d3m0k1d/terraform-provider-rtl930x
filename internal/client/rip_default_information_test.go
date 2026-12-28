package client

import "testing"

func TestParseRIPDefaultInformation(t *testing.T) {
	for _, test := range []struct {
		name       string
		lines      []string
		configured bool
		wantError  bool
	}{
		{name: "absent"},
		{name: "exact", lines: []string{"default-information originate"}, configured: true},
		{name: "other process setting", lines: []string{"distance 100"}},
		{name: "duplicate", lines: []string{"default-information originate", "default-information originate"}, wantError: true},
		{name: "unsupported option", lines: []string{"default-information originate route-map DEFAULT"}, wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			configured, err := parseRIPDefaultInformation(test.lines)
			if (err != nil) != test.wantError {
				t.Fatalf("parse error = %v, wantError=%t", err, test.wantError)
			}
			if err == nil && configured != test.configured {
				t.Fatalf("configured = %t, want %t", configured, test.configured)
			}
		})
	}
}
