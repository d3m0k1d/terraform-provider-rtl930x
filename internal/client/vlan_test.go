package client

import "testing"

func TestParseVLANOutput(t *testing.T) {
	output := `sw01#show vlan
VLAN Name         Type       Media     Ports
---- ------------ ---------- --------- ----------------------------------------
1    default      Static     ENET      Ethernet1/0/1
40   VLAN0040     Static     ENET      Ethernet1/0/1(T)
50   VLAN0050     Static     ENET      Ethernet1/0/2(T)
sw01#`

	got := parseVLANOutput(output)
	if len(got) != 3 {
		t.Fatalf("got %d VLANs, want 3", len(got))
	}
	if got[1] != (VLAN{ID: 40, Name: "VLAN0040"}) {
		t.Fatalf("got %#v, want %#v", got[1], VLAN{ID: 40, Name: "VLAN0040"})
	}
}
