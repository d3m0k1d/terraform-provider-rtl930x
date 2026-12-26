package client

import "testing"

func TestValidateVLANCount(t *testing.T) {
	for _, tc := range []struct {
		name, summary string
		count         int
		wantError     bool
	}{
		{"complete", "Existing Vlan:\n1 40 50\nTotal Existing Vlan:3", 3, false},
		{"truncated table", "Total Existing Vlan:3", 1, true},
		{"missing summary", "Existing Vlan:\n1 40 50", 3, true},
		{"invalid summary", "Total Existing Vlan:garbled", 3, true},
		{"duplicate summary", "Total Existing Vlan:3\nTotal Existing Vlan:3", 3, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := validateVLANCount(tc.summary, tc.count)
			if (err != nil) != tc.wantError {
				t.Fatalf("got error %v, wantError=%v", err, tc.wantError)
			}
		})
	}
}

func TestParseVLANTableRejectsIncompleteOutput(t *testing.T) {
	for _, tc := range []struct{ name, output string }{
		{"missing default VLAN", "VLAN Name Type Media Ports\n---- ---- ---- ---- ----\n40 VLAN0040 Static ENET"},
		{"malformed VLAN row", "VLAN Name Type Media Ports\n---- ---- ---- ---- ----\n1 default Static ENET\n40"},
		{"duplicate VLAN", "VLAN Name Type Media Ports\n---- ---- ---- ---- ----\n1 default Static ENET\n1 other Static ENET"},
		{"missing table", "unexpected output"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := parseVLANTable(tc.output); err == nil {
				t.Fatalf("accepted incomplete or malformed VLAN table: %q", tc.output)
			}
		})
	}
}

func TestParseVLANTableWithContinuedPorts(t *testing.T) {
	output := "VLAN Name Type Media Ports\n---- ---- ---- ---- ----\n1 default Static ENET Ethernet1/0/1\n    Ethernet1/0/2\n4093 TEST Static ENET\n"
	vlans, err := parseVLANTable(output)
	if err != nil {
		t.Fatal(err)
	}
	if len(vlans) != 2 || vlans[1] != (VLAN{ID: 4093, Name: "TEST"}) {
		t.Fatalf("unexpected VLANs: %#v", vlans)
	}
}

func TestValidVLANName(t *testing.T) {
	for _, tt := range []struct {
		name  string
		valid bool
	}{
		{"USERS-1", true}, {"", false}, {"foo\nno vlan 40", false}, {"two words", false},
	} {
		if got := validVLANName(tt.name); got != tt.valid {
			t.Errorf("validVLANName(%q) = %v", tt.name, got)
		}
	}
}

func TestCommandError(t *testing.T) {
	for _, tt := range []struct {
		output string
		failed bool
	}{
		{"", false}, {"VLAN Name\n1 default", false}, {"   ^\n% Invalid input detected at '^' marker.", true}, {"%ERROR: invalid", true},
	} {
		if got := commandError("test", tt.output); (got != nil) != tt.failed {
			t.Errorf("commandError(%q) = %v", tt.output, got)
		}
	}
}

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
