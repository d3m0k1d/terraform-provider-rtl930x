package client

import "testing"

func TestParseDHCPRelayInformation(t *testing.T) {
	for _, tt := range []struct {
		name      string
		output    string
		want      DHCPRelayInformation
		wantError bool
	}{
		{
			name: "server disabled and relay enabled",
			output: "ip dhcp server relay information option(i.e. option 82) is disabled\n" +
				"ip dhcp relay information option(i.e. option 82) is enabled\n",
			want: DHCPRelayInformation{RelayOptionEnabled: true},
		},
		{
			name: "both enabled",
			output: "ip dhcp server relay information option(i.e. option 82) is enabled\n" +
				"ip dhcp relay information option(i.e. option 82) is enabled\n",
			want: DHCPRelayInformation{ServerOptionEnabled: true, RelayOptionEnabled: true},
		},
		{
			name:      "missing status",
			output:    "ip dhcp relay information option(i.e. option 82) is enabled\n",
			wantError: true,
		},
		{
			name: "unknown status",
			output: "ip dhcp server relay information option(i.e. option 82) is unknown\n" +
				"ip dhcp relay information option(i.e. option 82) is enabled\n",
			wantError: true,
		},
		{
			name: "duplicate status",
			output: "ip dhcp server relay information option(i.e. option 82) is disabled\n" +
				"ip dhcp server relay information option(i.e. option 82) is enabled\n" +
				"ip dhcp relay information option(i.e. option 82) is enabled\n",
			wantError: true,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseDHCPRelayInformation(tt.output)
			if (err != nil) != tt.wantError {
				t.Fatalf("parseDHCPRelayInformation() error = %v; want error %v", err, tt.wantError)
			}
			if err == nil && got != tt.want {
				t.Fatalf("got %+v; want %+v", got, tt.want)
			}
		})
	}
}
