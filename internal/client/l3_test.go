package client

import "testing"

func TestParseRIPProcessConfig(t *testing.T) {
	for _, tt := range []struct {
		name       string
		config     string
		wantExists bool
		wantEmpty  bool
	}{
		{name: "absent", config: "!\nend\n"},
		{name: "empty process", config: "router rip\n!\nend\n", wantExists: true, wantEmpty: true},
		{name: "configured process", config: "router rip\n version 2\n!\nend\n", wantExists: true},
		{name: "other router ignored", config: "router ospf 1\n network 192.0.2.0/24 area 0\n!\n"},
		{name: "different section after RIP ignored", config: "router rip\n!\nrouter ospf 1\n network 192.0.2.0/24 area 0\n!\n", wantExists: true, wantEmpty: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			exists, empty := parseRIPProcessConfig(tt.config)
			if exists != tt.wantExists || empty != tt.wantEmpty {
				t.Fatalf("parseRIPProcessConfig() = (%t, %t), want (%t, %t)", exists, empty, tt.wantExists, tt.wantEmpty)
			}
		})
	}
}

func TestRIPNetworkStatementValidateAndCommand(t *testing.T) {
	for _, tt := range []struct {
		name    string
		prefix  string
		wantErr bool
	}{
		{name: "network prefix", prefix: "192.0.2.0/24"},
		{name: "host prefix", prefix: "192.0.2.1/32"},
		{name: "default prefix", prefix: "0.0.0.0/0"},
		{name: "IPv6", prefix: "2001:db8::/32", wantErr: true},
		{name: "noncanonical", prefix: "192.0.2.1/24", wantErr: true},
		{name: "missing prefix length", prefix: "192.0.2.0", wantErr: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			network := RIPNetworkStatement{Prefix: tt.prefix}
			if err := network.Validate(); (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %t", err, tt.wantErr)
			}
			if !tt.wantErr && network.Command() != "network "+tt.prefix {
				t.Fatalf("Command() = %q, want %q", network.Command(), "network "+tt.prefix)
			}
		})
	}
}

func TestParseRIPNetworkConfig(t *testing.T) {
	const wanted = "network 192.0.2.0/24"
	for _, tt := range []struct {
		name          string
		config        string
		wantProcess   bool
		wantStatement bool
		wantErr       bool
	}{
		{name: "process absent"},
		{name: "empty process", config: "router rip\n!\n", wantProcess: true},
		{name: "statement present", config: "router rip\n network 192.0.2.0/24\n!\n", wantProcess: true, wantStatement: true},
		{name: "different prefix", config: "router rip\n network 198.51.100.0/24\n!\n", wantProcess: true},
		{name: "other router ignored", config: "router ospf 1\n network 192.0.2.0/24 area 0\n!\n"},
		{name: "duplicate statement", config: "router rip\n network 192.0.2.0/24\n network 192.0.2.0/24\n!\n", wantProcess: true, wantErr: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			process, statement, err := parseRIPNetworkConfig(tt.config, wanted)
			if process != tt.wantProcess || statement != tt.wantStatement || (err != nil) != tt.wantErr {
				t.Fatalf("parseRIPNetworkConfig() = (%t, %t, %v), want (%t, %t, wantErr=%t)", process, statement, err, tt.wantProcess, tt.wantStatement, tt.wantErr)
			}
		})
	}
}

func TestEthernetPortACLBinding(t *testing.T) {
	for _, tt := range []struct {
		name        string
		config      string
		port        uint16
		wantName    string
		wantPresent bool
		wantErr     bool
	}{
		{
			name:        "interface name without whitespace",
			config:      "interface Ethernet1/0/5\n ip access-group EDGE in\n!\n",
			port:        5,
			wantName:    "EDGE",
			wantPresent: true,
		},
		{
			name:   "different port ignored",
			config: "interface ethernet 1/0/8\n ip access-group EDGE in\n!\n",
			port:   5,
		},
		{
			name:   "outbound ignored",
			config: "interface ethernet 1/0/5\n ip access-group EDGE out\n!\n",
			port:   5,
		},
		{
			name:    "duplicate inbound rejected",
			config:  "interface ethernet 1/0/5\n ip access-group EDGE in\n ip access-group OTHER in\n!\n",
			port:    5,
			wantErr: true,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			name, present, err := ethernetPortACLBinding(tt.config, tt.port)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ethernetPortACLBinding() error = %v; wantErr %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if name != tt.wantName || present != tt.wantPresent {
				t.Fatalf("ethernetPortACLBinding() = (%q, %t); want (%q, %t)", name, present, tt.wantName, tt.wantPresent)
			}
		})
	}
}

func TestStaticRouteValidate(t *testing.T) {
	for _, tt := range []struct {
		name    string
		route   StaticRoute
		wantErr bool
	}{
		{name: "IPv4 next hop", route: StaticRoute{Destination: "192.0.2.0/24", NextHop: "198.51.100.1"}},
		{name: "discard route", route: StaticRoute{Destination: "192.0.2.0/24", NextHop: "null0"}},
		{name: "host prefix", route: StaticRoute{Destination: "192.0.2.1/32", NextHop: "198.51.100.1"}},
		{name: "IPv6 destination", route: StaticRoute{Destination: "2001:db8::/32", NextHop: "198.51.100.1"}, wantErr: true},
		{name: "unmasked destination", route: StaticRoute{Destination: "192.0.2.1/24", NextHop: "198.51.100.1"}, wantErr: true},
		{name: "bad gateway", route: StaticRoute{Destination: "192.0.2.0/24", NextHop: "198.51.100.999"}, wantErr: true},
		{name: "command injection", route: StaticRoute{Destination: "192.0.2.0/24", NextHop: "198.51.100.1 end"}, wantErr: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.route.Validate()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v; wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestACLIPv4PrefixRuleValidate(t *testing.T) {
	for _, tt := range []struct {
		name string
		rule ACLIPv4PrefixRule
		want bool
	}{
		{
			name: "canonical IPv4 /24 prefixes",
			rule: ACLIPv4PrefixRule{Name: "EDGE", Source: "192.0.2.0/24", Destination: "198.51.100.0/24"},
			want: true,
		},
		{name: "invalid ACL name", rule: ACLIPv4PrefixRule{Name: "bad name", Source: "192.0.2.0/24", Destination: "198.51.100.0/24"}},
		{name: "IPv6 source", rule: ACLIPv4PrefixRule{Name: "EDGE", Source: "2001:db8::/24", Destination: "198.51.100.0/24"}},
		{name: "non /24 source", rule: ACLIPv4PrefixRule{Name: "EDGE", Source: "192.0.2.0/25", Destination: "198.51.100.0/24"}},
		{name: "unaligned destination", rule: ACLIPv4PrefixRule{Name: "EDGE", Source: "192.0.2.0/24", Destination: "198.51.100.1/24"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.rule.Validate()
			if (err == nil) != tt.want {
				t.Fatalf("Validate() error = %v, want valid=%t", err, tt.want)
			}
		})
	}
}

func TestOSPFNetworkValidate(t *testing.T) {
	for _, tt := range []struct {
		name    string
		network OSPFNetwork
		wantErr bool
	}{
		{name: "numeric area", network: OSPFNetwork{ProcessID: 1, Prefix: "192.0.2.0/24", Area: "0"}},
		{name: "dotted area", network: OSPFNetwork{ProcessID: 65535, Prefix: "192.0.2.0/24", Area: "0.0.0.1"}},
		{name: "max area", network: OSPFNetwork{ProcessID: 1, Prefix: "192.0.2.0/24", Area: "4294967295"}},
		{name: "zero process", network: OSPFNetwork{Prefix: "192.0.2.0/24", Area: "0"}, wantErr: true},
		{name: "unmasked prefix", network: OSPFNetwork{ProcessID: 1, Prefix: "192.0.2.5/24", Area: "0"}, wantErr: true},
		{name: "IPv6 prefix", network: OSPFNetwork{ProcessID: 1, Prefix: "2001:db8::/32", Area: "0"}, wantErr: true},
		{name: "area overflow", network: OSPFNetwork{ProcessID: 1, Prefix: "192.0.2.0/24", Area: "4294967296"}, wantErr: true},
		{name: "area injection", network: OSPFNetwork{ProcessID: 1, Prefix: "192.0.2.0/24", Area: "0 end"}, wantErr: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.network.Validate()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v; wantErr %v", err, tt.wantErr)
			}
		})
	}
}
