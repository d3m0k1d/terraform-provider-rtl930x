package client

import "testing"

func TestACLIPv4TCPDestinationPortRuleValidate(t *testing.T) {
	for _, test := range []struct {
		name  string
		rule  ACLIPv4TCPDestinationPortRule
		valid bool
	}{
		{name: "port zero accepted by firmware range", rule: ACLIPv4TCPDestinationPortRule{Name: "EDGE", Source: "192.0.2.0/24", DestinationPort: 0}, valid: true},
		{name: "port 80", rule: ACLIPv4TCPDestinationPortRule{Name: "EDGE", Source: "192.0.2.0/24", DestinationPort: 80}, valid: true},
		{name: "port 443", rule: ACLIPv4TCPDestinationPortRule{Name: "EDGE", Source: "192.0.2.0/24", DestinationPort: 443}, valid: true},
		{name: "maximum port", rule: ACLIPv4TCPDestinationPortRule{Name: "EDGE", Source: "192.0.2.0/24", DestinationPort: 65535}, valid: true},
		{name: "invalid ACL name", rule: ACLIPv4TCPDestinationPortRule{Name: "bad name", Source: "192.0.2.0/24", DestinationPort: 80}},
		{name: "IPv6 source", rule: ACLIPv4TCPDestinationPortRule{Name: "EDGE", Source: "2001:db8::/24", DestinationPort: 80}},
		{name: "wrong prefix length", rule: ACLIPv4TCPDestinationPortRule{Name: "EDGE", Source: "192.0.2.0/25", DestinationPort: 80}},
		{name: "unaligned prefix", rule: ACLIPv4TCPDestinationPortRule{Name: "EDGE", Source: "192.0.2.1/24", DestinationPort: 80}},
		{name: "negative port", rule: ACLIPv4TCPDestinationPortRule{Name: "EDGE", Source: "192.0.2.0/24", DestinationPort: -1}},
		{name: "port too large", rule: ACLIPv4TCPDestinationPortRule{Name: "EDGE", Source: "192.0.2.0/24", DestinationPort: 65536}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := test.rule.Validate(); (err == nil) != test.valid {
				t.Fatalf("Validate() error = %v, valid = %t", err, test.valid)
			}
		})
	}
}

func TestACLIPv4TCPDestinationPortRuleCommand(t *testing.T) {
	rule := ACLIPv4TCPDestinationPortRule{Name: "EDGE", Source: "192.0.2.0/24", DestinationPort: 80}
	if got, want := rule.Command(), "permit tcp 192.0.2.0 255.255.255.0 any-destination d-port 80"; got != want {
		t.Fatalf("Command() = %q, want %q", got, want)
	}
}
