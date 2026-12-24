package input_test

import (
	"testing"

	"webtyp.com/input"
)

func TestFormatPhoneGroupsTheNationalDigits(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"chilean mobile", "+56935442203", "+56 9 3544 2203"},
		{"eight national digits", "+5622225393", "+56 2222 5393"},
		{"not international is left alone", "935442203", "935442203"},
		{"empty", "", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := input.FormatPhone(tc.in); got != tc.want {
				t.Errorf("FormatPhone(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
