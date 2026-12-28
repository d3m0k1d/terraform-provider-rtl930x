package client

import "testing"

func TestRIPDistanceValidateCommandAndParse(t *testing.T) {
	valid := RIPDistance{Value: 100}
	if err := valid.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	if got, want := valid.Command(), "distance 100"; got != want {
		t.Fatalf("Command() = %q, want %q", got, want)
	}
	got, configured, err := parseRIPDistance([]string{valid.Command()})
	if err != nil || !configured || got != valid {
		t.Fatalf("parseRIPDistance() = (%+v, %t, %v), want (%+v, true, nil)", got, configured, err, valid)
	}
	sourcePrefix := RIPDistance{Value: 100, SourcePrefix: "192.0.2.0/24"}
	if got, want := sourcePrefix.Command(), "distance 100 192.0.2.0/24"; got != want {
		t.Fatalf("source-prefix Command() = %q, want %q", got, want)
	}
	parsedSource, sourceConfigured, err := parseRIPDistance([]string{sourcePrefix.Command()})
	if err != nil || !sourceConfigured || parsedSource != sourcePrefix {
		t.Fatalf("parseRIPDistance(source prefix) = (%+v, %t, %v)", parsedSource, sourceConfigured, err)
	}
	for _, value := range []RIPDistance{{Value: 0}, {Value: 256}} {
		if err := value.Validate(); err == nil {
			t.Errorf("Validate(%+v) succeeded outside supported range", value)
		}
	}
}

func TestParseRIPDistanceRejectsUnsupportedForms(t *testing.T) {
	for _, lines := range [][]string{
		{"distance invalid"},
		{"distance 100 192.0.2.1/24"},
		{"distance 100", "distance 120"},
	} {
		if _, _, err := parseRIPDistance(lines); err == nil {
			t.Errorf("parseRIPDistance(%v) succeeded", lines)
		}
	}
}
