package client

import "testing"

func TestRIPDefaultMetricValidateAndCommand(t *testing.T) {
	for _, test := range []struct {
		name    string
		metric  int
		command string
		wantErr bool
	}{
		{name: "minimum", metric: 1, command: "default-metric 1"},
		{name: "maximum", metric: 16, command: "default-metric 16"},
		{name: "below range", metric: 0, wantErr: true},
		{name: "above range", metric: 17, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			setting := RIPDefaultMetric{Metric: test.metric}
			if err := setting.Validate(); (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %t", err, test.wantErr)
			}
			if !test.wantErr && setting.Command() != test.command {
				t.Fatalf("Command() = %q, want %q", setting.Command(), test.command)
			}
		})
	}
}

func TestParseRIPDefaultMetric(t *testing.T) {
	testRIPSettingParser(t, parseRIPDefaultMetric, []struct {
		name       string
		lines      []string
		want       int
		configured bool
		wantErr    bool
	}{
		{name: "absent"},
		{name: "configured", lines: []string{"default-metric 7"}, want: 7, configured: true},
		{name: "unrelated line", lines: []string{"network 192.0.2.0/24"}},
		{name: "invalid metric", lines: []string{"default-metric 17"}, wantErr: true},
		{name: "malformed metric", lines: []string{"default-metric nope"}, wantErr: true},
		{name: "duplicate", lines: []string{"default-metric 7", "default-metric 8"}, wantErr: true},
	})
}
