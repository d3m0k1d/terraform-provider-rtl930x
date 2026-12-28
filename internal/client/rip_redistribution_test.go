package client

import (
	"strconv"
	"testing"
)

func TestRIPRedistributionValidateAndCommand(t *testing.T) {
	metric := 7
	for _, test := range []struct {
		name    string
		setting RIPRedistribution
		command string
		wantErr bool
	}{
		{name: "BGP", setting: RIPRedistribution{Source: "bgp"}, command: "redistribute bgp"},
		{name: "kernel", setting: RIPRedistribution{Source: "kernel"}, command: "redistribute kernel"},
		{name: "IS-IS", setting: RIPRedistribution{Source: "isis"}, command: "redistribute isis"},
		{name: "static metric", setting: RIPRedistribution{Source: "static", Metric: &metric}, command: "redistribute static metric 7"},
		{name: "OSPF", setting: RIPRedistribution{Source: "ospf", ProcessID: 1}, command: "redistribute ospf 1"},
		{name: "OSPF metric", setting: RIPRedistribution{Source: "ospf", ProcessID: 1, Metric: &metric}, command: "redistribute ospf 1 metric 7"},
		{name: "OSPF maximum process ID", setting: RIPRedistribution{Source: "ospf", ProcessID: 65535}, command: "redistribute ospf 65535"},
		{name: "connected metric", setting: RIPRedistribution{Source: "connected", Metric: &metric}, command: "redistribute connected metric 7"},
		{name: "unsupported source", setting: RIPRedistribution{Source: "eigrp"}, wantErr: true},
		{name: "OSPF missing process ID", setting: RIPRedistribution{Source: "ospf"}, wantErr: true},
		{name: "OSPF process ID too small", setting: RIPRedistribution{Source: "ospf", ProcessID: -1}, wantErr: true},
		{name: "OSPF process ID too large", setting: RIPRedistribution{Source: "ospf", ProcessID: 65536}, wantErr: true},
		{name: "unexpected process ID", setting: RIPRedistribution{Source: "bgp", ProcessID: 1}, wantErr: true},
		{name: "unsupported source with metric", setting: RIPRedistribution{Source: "eigrp", Metric: &metric}, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := test.setting.Validate()
			if (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %t", err, test.wantErr)
			}
			if !test.wantErr {
				if got := test.setting.Command(); got != test.command {
					t.Fatalf("Command() = %q, want %q", got, test.command)
				}
			}
		})
	}
}

func TestRIPRedistributionConnectedMetricValidation(t *testing.T) {
	for _, metric := range []int{-1, 0, 7, 16, 17} {
		t.Run(strconv.Itoa(metric), func(t *testing.T) {
			setting := RIPRedistribution{Source: "connected", Metric: &metric}
			err := setting.Validate()
			wantErr := metric < 0 || metric > 16
			if (err != nil) != wantErr {
				t.Fatalf("Validate() error = %v, wantErr %t", err, wantErr)
			}
		})
	}
}

func TestParseRIPRedistribution(t *testing.T) {
	metric := 7
	metricFive := 5
	for _, test := range []struct {
		name    string
		lines   []string
		setting RIPRedistribution
		want    bool
		wantErr bool
	}{
		{name: "absent BGP", setting: RIPRedistribution{Source: "bgp"}},
		{name: "exact BGP", lines: []string{"redistribute bgp"}, setting: RIPRedistribution{Source: "bgp"}, want: true},
		{name: "other source ignored", lines: []string{"redistribute static"}, setting: RIPRedistribution{Source: "bgp"}},
		{name: "exact BGP metric", lines: []string{"redistribute bgp metric 5"}, setting: RIPRedistribution{Source: "bgp", Metric: &metricFive}, want: true},
		{name: "bare BGP unsupported by metric setting", lines: []string{"redistribute bgp"}, setting: RIPRedistribution{Source: "bgp", Metric: &metric}, wantErr: true},
		{name: "bare IS-IS unsupported by metric setting", lines: []string{"redistribute isis"}, setting: RIPRedistribution{Source: "isis", Metric: &metric}, wantErr: true},
		{name: "duplicate BGP", lines: []string{"redistribute bgp", "redistribute bgp"}, setting: RIPRedistribution{Source: "bgp"}, wantErr: true},
		{name: "exact OSPF", lines: []string{"redistribute ospf 65000"}, setting: RIPRedistribution{Source: "ospf", ProcessID: 65000}, want: true},
		{name: "exact OSPF metric", lines: []string{"redistribute ospf 65000 metric 7"}, setting: RIPRedistribution{Source: "ospf", ProcessID: 65000, Metric: &metric}, want: true},
		{name: "different OSPF metric unsupported", lines: []string{"redistribute ospf 65000 metric 8"}, setting: RIPRedistribution{Source: "ospf", ProcessID: 65000, Metric: &metric}, wantErr: true},
		{name: "different OSPF process ignored", lines: []string{"redistribute ospf 65001"}, setting: RIPRedistribution{Source: "ospf", ProcessID: 65000}},
		{name: "OSPF options unsupported", lines: []string{"redistribute ospf 65000 route-map RIP"}, setting: RIPRedistribution{Source: "ospf", ProcessID: 65000}, wantErr: true},
		{name: "same OSPF process duplicate", lines: []string{"redistribute ospf 65000", "redistribute ospf 65000"}, setting: RIPRedistribution{Source: "ospf", ProcessID: 65000}, wantErr: true},
		{name: "exact connected metric", lines: []string{"redistribute connected metric 7"}, setting: RIPRedistribution{Source: "connected", Metric: &metric}, want: true},
		{name: "exact static metric", lines: []string{"redistribute static metric 7"}, setting: RIPRedistribution{Source: "static", Metric: &metric}, want: true},
		{name: "connected metric unsupported by bare setting", lines: []string{"redistribute connected metric 7"}, setting: RIPRedistribution{Source: "connected"}, wantErr: true},
		{name: "bare connected unsupported by metric setting", lines: []string{"redistribute connected"}, setting: RIPRedistribution{Source: "connected", Metric: &metric}, wantErr: true},
		{name: "different connected metric unsupported", lines: []string{"redistribute connected metric 8"}, setting: RIPRedistribution{Source: "connected", Metric: &metric}, wantErr: true},
		{name: "static metric unsupported by bare setting", lines: []string{"redistribute static metric 7"}, setting: RIPRedistribution{Source: "static"}, wantErr: true},
		{name: "bare static unsupported by metric setting", lines: []string{"redistribute static"}, setting: RIPRedistribution{Source: "static", Metric: &metric}, wantErr: true},
		{name: "different static metric unsupported", lines: []string{"redistribute static metric 8"}, setting: RIPRedistribution{Source: "static", Metric: &metric}, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseRIPRedistribution(test.lines, test.setting)
			if got != test.want || (err != nil) != test.wantErr {
				t.Fatalf("parseRIPRedistribution() = (%t, %v), want (%t, error=%t)", got, err, test.want, test.wantErr)
			}
		})
	}
}
