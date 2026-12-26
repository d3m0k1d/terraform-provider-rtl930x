package client

import "testing"

func TestParseDHCPPool(t *testing.T) {
	config := "!\nip dhcp pool TEST\n network-address 192.0.2.0 255.255.255.0\n max-lease-time infinite\n default-router 192.0.2.1\n dns-server 192.0.2.53\n!\nend"
	want := DHCPPool{Name: "TEST", Network: "192.0.2.0/24", Router: "192.0.2.1", DNS: "192.0.2.53"}
	p, err := parseDHCPPool(config, "TEST")
	if err != nil || p == nil || *p != want {
		t.Fatalf("got %+v, %v", p, err)
	}
	p, err = parseDHCPPool(config, "OTHER")
	if err != nil || p != nil {
		t.Fatalf("absent: %+v, %v", p, err)
	}
	for _, bad := range []string{"", "!\nip dhcp pool TEST\n network-address 192.0.2.0 255.255.255.0\nend", "!\nip dhcp pool TEST\n domain-name example.org\n!\nend"} {
		if _, err := parseDHCPPool(bad, "TEST"); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestDHCPPoolValidate(t *testing.T) {
	good := DHCPPool{Name: "TEST", Network: "192.0.2.0/24", Router: "192.0.2.1", DNS: "192.0.2.53"}
	if err := good.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []DHCPPool{{Name: "test\nend", Network: good.Network, Router: good.Router, DNS: good.DNS}, {Name: good.Name, Network: "192.0.2.1/24", Router: good.Router, DNS: good.DNS}, {Name: good.Name, Network: "192.0.2.0/31", Router: good.Router, DNS: good.DNS}, {Name: good.Name, Network: good.Network, Router: "::1", DNS: good.DNS}} {
		if err := bad.Validate(); err == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
}

func TestParseDHCPServerEnabled(t *testing.T) {
	for _, tt := range []struct {
		name      string
		config    string
		want      bool
		wantError bool
	}{
		{"enabled", "!\nservice dhcp\n!\nend", true, false},
		{"disabled", "!\nhostname sw01\n!\nend", false, false},
		{"incomplete", "!\nservice dhcp", false, true},
		{"duplicate", "!\nservice dhcp\nservice dhcp\nend", false, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseDHCPServerEnabled(tt.config)
			if (err != nil) != tt.wantError || got != tt.want {
				t.Fatalf("got (%v, %v); want (%v, error=%v)", got, err, tt.want, tt.wantError)
			}
		})
	}
}
