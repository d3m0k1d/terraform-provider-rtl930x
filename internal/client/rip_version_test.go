package client

import "testing"

func TestRIPVersionValidateAndCommand(t *testing.T) {
	for _, test := range []struct {
		name    string
		version int
		want    string
		wantErr bool
	}{
		{name: "version one", version: 1, want: "version 1"},
		{name: "default version is not explicit", version: 2, wantErr: true},
		{name: "zero", version: 0, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			setting := RIPVersion{Version: test.version}
			if err := setting.Validate(); (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %t", err, test.wantErr)
			}
			if !test.wantErr && setting.Command() != test.want {
				t.Fatalf("Command() = %q, want %q", setting.Command(), test.want)
			}
		})
	}
}

func testRIPSettingParser[T comparable](
	t *testing.T,
	parse func([]string) (T, bool, error),
	tests []struct {
		name       string
		lines      []string
		want       T
		configured bool
		wantErr    bool
	},
) {
	t.Helper()
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, configured, err := parse(test.lines)
			if (err != nil) != test.wantErr || got != test.want || configured != test.configured {
				t.Fatalf("parse() = (%v, %t, %v), want (%v, %t, err=%t)", got, configured, err, test.want, test.configured, test.wantErr)
			}
		})
	}
}

func TestParseRIPVersion(t *testing.T) {
	testRIPSettingParser(t, parseRIPVersion, []struct {
		name       string
		lines      []string
		want       int
		configured bool
		wantErr    bool
	}{
		{name: "unset"},
		{name: "version one", lines: []string{"version 1"}, want: 1, configured: true},
		{name: "default version is not rendered", lines: []string{"network 192.0.2.0/24"}},
		{name: "unsupported explicit version", lines: []string{"version 2"}, wantErr: true},
		{name: "malformed", lines: []string{"version one"}, wantErr: true},
		{name: "duplicate", lines: []string{"version 1", "version 1"}, wantErr: true},
	})
}
