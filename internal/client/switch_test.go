package client

import "testing"

func TestParseVLANByID(t *testing.T) {
	for _, tt := range []struct {
		name      string
		output    string
		id        uint16
		wantName  string
		wantFound bool
		wantError bool
	}{
		{
			name:      "found",
			output:    "VLAN Name Type Media Ports\n---- ---- ---- ---- ----\n40 VLAN0040 Static ENET\n                    Ethernet1/0/3 Ethernet1/0/5\n",
			id:        40,
			wantName:  "VLAN0040",
			wantFound: true,
		},
		{
			name:   "confirmed absent",
			output: "VLAN Name Type Media Ports\n---- ---- ---- ---- ----\n",
			id:     40,
		},
		{
			name:      "unexpected VLAN ID",
			output:    "VLAN Name Type Media Ports\n---- ---- ---- ---- ----\n41 VLAN0041 Static ENET\n",
			id:        40,
			wantError: true,
		},
		{
			name:      "malformed output",
			output:    "VLAN Name Type Media Ports\nnot a separator\n",
			id:        40,
			wantError: true,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, found, err := parseVLANByID(tt.output, tt.id)
			if (err != nil) != tt.wantError {
				t.Fatalf("error = %v; want error %v", err, tt.wantError)
			}
			if err != nil {
				return
			}
			if found != tt.wantFound || got.ID != tt.id && found || got.Name != tt.wantName {
				t.Fatalf("got (%+v, %v); want name %q, found %v", got, found, tt.wantName, tt.wantFound)
			}
		})
	}
}
