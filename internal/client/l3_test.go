package client

import "testing"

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
