package client

import "testing"

func TestDHCPExclusionValidateAndID(t *testing.T) {
	for _, tt := range []struct {
		name      string
		exclusion DHCPExclusion
		wantID    string
		wantError bool
	}{
		{
			name:      "single address",
			exclusion: DHCPExclusion{Start: "192.0.2.10"},
			wantID:    "192.0.2.10",
		},
		{
			name:      "inclusive range",
			exclusion: DHCPExclusion{Start: "192.0.2.10", End: "192.0.2.20"},
			wantID:    "192.0.2.10-192.0.2.20",
		},
		{
			name:      "IPv6 rejected",
			exclusion: DHCPExclusion{Start: "2001:db8::1"},
			wantError: true,
		},
		{
			name:      "descending range rejected",
			exclusion: DHCPExclusion{Start: "192.0.2.20", End: "192.0.2.10"},
			wantError: true,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.exclusion.Validate()
			if (err != nil) != tt.wantError {
				t.Fatalf("Validate() error = %v; want error %v", err, tt.wantError)
			}
			if err == nil && tt.exclusion.ID() != tt.wantID {
				t.Fatalf("ID() = %q; want %q", tt.exclusion.ID(), tt.wantID)
			}
		})
	}
}

func TestParseDHCPExclusions(t *testing.T) {
	for _, tt := range []struct {
		name      string
		config    string
		want      []DHCPExclusion
		wantError bool
	}{
		{
			name: "single and range",
			config: "!\nip dhcp excluded-address 192.0.2.10\n" +
				"ip dhcp excluded-address 192.0.2.20 192.0.2.30\n" +
				"ip dhcp pool TEST\n network-address 192.0.2.0 255.255.255.0\n!\nend",
			want: []DHCPExclusion{
				{Start: "192.0.2.10"},
				{Start: "192.0.2.20", End: "192.0.2.30"},
			},
		},
		{
			name:   "no exclusions",
			config: "!\nip dhcp pool TEST\n!\nend",
			want:   []DHCPExclusion{},
		},
		{
			name:      "incomplete config",
			config:    "!\nip dhcp excluded-address 192.0.2.10",
			wantError: true,
		},
		{
			name:      "invalid address",
			config:    "!\nip dhcp excluded-address 192.0.2.999\nend",
			wantError: true,
		},
		{
			name:      "descending range",
			config:    "!\nip dhcp excluded-address 192.0.2.20 192.0.2.10\nend",
			wantError: true,
		},
		{
			name:      "duplicate entry",
			config:    "!\nip dhcp excluded-address 192.0.2.10\nip dhcp excluded-address 192.0.2.10\nend",
			wantError: true,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseDHCPExclusions(tt.config)
			if (err != nil) != tt.wantError {
				t.Fatalf("parseDHCPExclusions() error = %v; want error %v", err, tt.wantError)
			}
			if err == nil {
				if len(got) != len(tt.want) {
					t.Fatalf("got %v; want %v", got, tt.want)
				}
				for i := range got {
					if got[i] != tt.want[i] {
						t.Fatalf("got %v; want %v", got, tt.want)
					}
				}
			}
		})
	}
}
