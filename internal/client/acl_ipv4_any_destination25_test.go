package client

import "testing"

func TestACLIPv4AnyDestination25RuleValidate(t *testing.T) {
	for _, test := range []struct {
		name    string
		rule    ACLIPv4AnyDestination25Rule
		wantErr bool
	}{
		{name: "valid", rule: ACLIPv4AnyDestination25Rule{Name: "EDGE", Source: "192.0.2.0/25"}},
		{name: "invalid ACL name", rule: ACLIPv4AnyDestination25Rule{Name: "bad name", Source: "192.0.2.0/25"}, wantErr: true},
		{name: "IPv6 source", rule: ACLIPv4AnyDestination25Rule{Name: "EDGE", Source: "2001:db8::/25"}, wantErr: true},
		{name: "wrong prefix length", rule: ACLIPv4AnyDestination25Rule{Name: "EDGE", Source: "192.0.2.0/24"}, wantErr: true},
		{name: "unaligned source", rule: ACLIPv4AnyDestination25Rule{Name: "EDGE", Source: "192.0.2.1/25"}, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := test.rule.Validate(); (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %t", err, test.wantErr)
			}
		})
	}
}
