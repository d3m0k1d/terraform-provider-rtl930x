package client

import "testing"

func TestRIPTimersValidateCommandAndParse(t *testing.T) {
	valid := RIPTimers{Update: 31, Timeout: 181, Garbage: 121}
	if err := valid.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	if got, want := valid.Command(), "timers basic 31 181 121"; got != want {
		t.Fatalf("Command() = %q, want %q", got, want)
	}
	got, configured, err := parseRIPTimers([]string{valid.Command()})
	if err != nil || !configured || got != valid {
		t.Fatalf("parseRIPTimers() = (%+v, %t, %v), want (%+v, true, nil)", got, configured, err, valid)
	}
	for _, value := range []RIPTimers{{Update: 4, Timeout: 180, Garbage: 120}, {Update: 30, Timeout: 4, Garbage: 120}, {Update: 30, Timeout: 180, Garbage: 4}} {
		if err := value.Validate(); err == nil {
			t.Errorf("Validate(%+v) succeeded below supported range", value)
		}
	}
}

func TestParseRIPTimersRejectsUnsupportedForms(t *testing.T) {
	for _, lines := range [][]string{
		{"timers basic invalid 180 120"},
		{"timers basic 30 180"},
		{"timers something 30 180 120"},
		{"timers basic 30 180 120", "timers basic 31 181 121"},
	} {
		if _, _, err := parseRIPTimers(lines); err == nil {
			t.Errorf("parseRIPTimers(%v) succeeded", lines)
		}
	}
}
