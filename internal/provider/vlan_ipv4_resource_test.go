package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestValidVLANIPv4(t *testing.T) {
	for _, tt := range []struct {
		name      string
		id        int64
		cidr      string
		wantError bool
	}{
		{"valid", 40, "192.0.2.1/24", false},
		{"invalid ID", 4095, "192.0.2.1/24", true},
		{"IPv6", 40, "2001:db8::1/64", true},
		{"missing prefix", 40, "192.0.2.1", true},
		{"injection", 40, "192.0.2.1/24\nno vlan 40", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := validVLANIPv4(vlanIPv4Model{VLANID: types.Int64Value(tt.id), CIDR: types.StringValue(tt.cidr)})
			if (err != nil) != tt.wantError {
				t.Fatalf("got error %v, wantError=%v", err, tt.wantError)
			}
		})
	}
}
