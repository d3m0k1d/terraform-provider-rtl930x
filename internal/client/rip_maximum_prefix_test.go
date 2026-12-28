package client

import "testing"

func TestRIPMaximumPrefixValidateCommandAndParse(t *testing.T) {
	valid := RIPMaximumPrefix{Maximum: 1000, WarningPercent: 80}
	if err := valid.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	if got, want := valid.Command(), "maximum-prefix 1000 80"; got != want {
		t.Fatalf("Command() = %q, want %q", got, want)
	}
	got, configured, err := parseRIPMaximumPrefix([]string{valid.Command()})
	if err != nil || !configured || got != valid {
		t.Fatalf("parseRIPMaximumPrefix() = (%+v, %t, %v), want (%+v, true, nil)", got, configured, err, valid)
	}
	defaultWarning := RIPMaximumPrefix{Maximum: 1000}
	if got, want := defaultWarning.Command(), "maximum-prefix 1000"; got != want {
		t.Fatalf("default-warning Command() = %q, want %q", got, want)
	}
	parsedDefault, defaultConfigured, err := parseRIPMaximumPrefix([]string{defaultWarning.Command()})
	if err != nil || !defaultConfigured || parsedDefault != defaultWarning {
		t.Fatalf("parseRIPMaximumPrefix(default warning) = (%+v, %t, %v)", parsedDefault, defaultConfigured, err)
	}
	for _, value := range []RIPMaximumPrefix{
		{Maximum: 0, WarningPercent: 80},
		{Maximum: 65536, WarningPercent: 80},
		{Maximum: 1000, WarningPercent: -1},
		{Maximum: 1000, WarningPercent: 101},
	} {
		if err := value.Validate(); err == nil {
			t.Errorf("Validate(%+v) succeeded outside supported range", value)
		}
	}
}

func TestParseRIPMaximumPrefixRejectsUnsupportedForms(t *testing.T) {
	for _, lines := range [][]string{
		{"maximum-prefix invalid 80"},
		{"maximum-prefix"},
		{"maximum-prefix 1000 80 extra"},
		{"maximum-prefix 1000 80", "maximum-prefix 2000 90"},
	} {
		if _, _, err := parseRIPMaximumPrefix(lines); err == nil {
			t.Errorf("parseRIPMaximumPrefix(%v) succeeded", lines)
		}
	}
}
