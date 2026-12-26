package client

import "testing"

func TestParseVLANIPv4(t *testing.T) {
	for _, tt := range []struct {
		name, output, want string
		wantError          bool
	}{
		{"configured", "!\ninterface Vlan1\n ip address 192.168.31.3 255.255.255.0\n!", "192.168.31.3/24", false},
		{"empty", "!\ninterface Vlan1\n!", "", false},
		{"wrong interface", "interface Vlan2\n!", "", true},
		{"dynamic address", "interface Vlan1\n ip address dhcp\n!", "", true},
		{"invalid mask", "interface Vlan1\n ip address 192.0.2.1 255.0.255.0\n!", "", true},
		{"multiple addresses", "interface Vlan1\n ip address 192.0.2.1 255.255.255.0\n ip address 192.0.2.2 255.255.255.0\n!", "", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseVLANIPv4(tt.output, 1)
			if (err != nil) != tt.wantError || got != tt.want {
				t.Fatalf("got %q, %v; want %q, error=%v", got, err, tt.want, tt.wantError)
			}
		})
	}
}
