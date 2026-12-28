package client

import "testing"

func TestParseRIPBareRedistribution(t *testing.T) {
	for _, test := range []struct {
		name      string
		source    string
		lines     []string
		want      bool
		wantError string
	}{
		{name: "connected absent", source: "connected"},
		{name: "connected exact", source: "connected", lines: []string{"redistribute connected"}, want: true},
		{name: "connected other source", source: "connected", lines: []string{"redistribute static"}},
		{name: "connected options rejected", source: "connected", lines: []string{"redistribute connected metric 5"}, wantError: "unsupported RIP connected redistribution options"},
		{name: "connected duplicate rejected", source: "connected", lines: []string{"redistribute connected", "redistribute connected"}, wantError: "duplicate RIP connected redistribution statement"},
		{name: "static absent", source: "static"},
		{name: "static exact", source: "static", lines: []string{"redistribute static"}, want: true},
		{name: "static other source", source: "static", lines: []string{"redistribute connected"}},
		{name: "static options rejected", source: "static", lines: []string{"redistribute static metric 5"}, wantError: "unsupported RIP static redistribution options"},
		{name: "static duplicate rejected", source: "static", lines: []string{"redistribute static", "redistribute static"}, wantError: "duplicate RIP static redistribution statement"},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseRIPBareRedistribution(test.lines, test.source)
			if got != test.want {
				t.Fatalf("parseRIPBareRedistribution() = %t, want %t (error %v)", got, test.want, err)
			}
			if test.wantError == "" {
				if err != nil {
					t.Fatalf("parseRIPBareRedistribution() error = %v, want nil", err)
				}
			} else if err == nil || err.Error() != test.wantError {
				t.Fatalf("parseRIPBareRedistribution() error = %v, want %q", err, test.wantError)
			}
		})
	}
}
