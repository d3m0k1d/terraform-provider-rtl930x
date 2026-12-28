package client

import "testing"

func TestRIPReceiveBufferSizeValidateAndCommand(t *testing.T) {
	valid := RIPReceiveBufferSize{Bytes: 8192}
	if err := valid.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	if got, want := valid.Command(), "recv-buffer-size 8192"; got != want {
		t.Fatalf("Command() = %q, want %q", got, want)
	}
	for _, value := range []int{8191, 2147483648, -1} {
		if err := (RIPReceiveBufferSize{Bytes: value}).Validate(); err == nil {
			t.Errorf("Validate(%d) succeeded", value)
		}
	}
}

func TestParseRIPReceiveBufferSize(t *testing.T) {
	for _, test := range []struct {
		name       string
		lines      []string
		want       RIPReceiveBufferSize
		configured bool
		wantError  bool
	}{
		{name: "absent"},
		{name: "exact", lines: []string{"recv-buffer-size 8192"}, want: RIPReceiveBufferSize{Bytes: 8192}, configured: true},
		{name: "other process setting", lines: []string{"distance 100"}},
		{name: "malformed", lines: []string{"recv-buffer-size no"}, wantError: true},
		{name: "out of range", lines: []string{"recv-buffer-size 8191"}, wantError: true},
		{name: "duplicate", lines: []string{"recv-buffer-size 8192", "recv-buffer-size 8192"}, wantError: true},
		{name: "extra option", lines: []string{"recv-buffer-size 8192 extra"}, wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, configured, err := parseRIPReceiveBufferSize(test.lines)
			if (err != nil) != test.wantError {
				t.Fatalf("parse error = %v, wantError=%t", err, test.wantError)
			}
			if err == nil && (configured != test.configured || got != test.want) {
				t.Fatalf("parsed = (%+v, %t), want (%+v, %t)", got, configured, test.want, test.configured)
			}
		})
	}
}
