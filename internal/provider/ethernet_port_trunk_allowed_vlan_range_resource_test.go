package provider

import "testing"

func TestParseTrunkVLANRange(t *testing.T) {
	for _, test := range []struct {
		input string
		valid bool
	}{
		{input: "2-4", valid: true},
		{input: "1-4094", valid: true},
		{input: "2-2"},
		{input: "0-4"},
		{input: "2-4095"},
		{input: "4-2"},
		{input: "2,4"},
		{input: "all"},
		{input: " 2-4"},
	} {
		t.Run(test.input, func(t *testing.T) {
			start, end, err := parseTrunkVLANRange(test.input)
			if (err == nil) != test.valid {
				t.Fatalf("parseTrunkVLANRange(%q) = (%d, %d, %v), valid=%t", test.input, start, end, err, test.valid)
			}
		})
	}
}
