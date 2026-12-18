package input_test

import (
	"testing"

	"webtyp.com/input"
)

// Every way a person writes the same RUT normalizes to the same value, so a lookup by RUT never misses a
// record that already exists (Pa100T ended up with 354 duplicated patients because the search missed).
func TestNormalizeRUT_AnyWayItIsWritten(t *testing.T) {
	for _, written := range []string{"8123456-6", "81234566", "8.123.456-6", "08.123.456-6", "8 123 456-6", " 8.123.456 - 6 ", "008123456-6"} {
		if got, err := input.NormalizeRUT(written); err != nil || got != "8123456-6" {
			t.Errorf("NormalizeRUT(%q) = %q, %v; want 8123456-6", written, got, err)
		}
	}
	if got, err := input.NormalizeRUT("10.219.781-k"); err != nil || got != "10219781-K" {
		t.Errorf("lower-case k: %q, %v", got, err)
	}
	for _, bad := range []string{"", "0", "000000-0", "8123456-7", "8a23456-6"} {
		if got, err := input.NormalizeRUT(bad); err == nil {
			t.Errorf("NormalizeRUT(%q) = %q, want an error", bad, got)
		}
	}
	if d := input.RutCheckDigit("12345678"); d != "5" {
		t.Errorf("RutCheckDigit(12345678) = %q, want 5", d)
	}
}

func TestFormatRUTSeparatesThousandsInEveryWayOfWritingIt(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"canonical", "5992741-8", "5.992.741-8"},
		{"already formatted", "5.992.741-8", "5.992.741-8"},
		{"spaces and no hyphen", " 5992741 8 ", "5.992.741-8"},
		{"leading zero", "05992741-8", "5.992.741-8"},
		{"check digit K", "19797320-k", "19.797.320-K"},
		{"short body", "1-9", "1-9"},
		{"invalid check digit is shown untouched", "5992741-1", "5992741-1"},
		{"not a RUT is shown untouched", "hello", "hello"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := input.FormatRUT(tc.in); got != tc.want {
				t.Errorf("FormatRUT(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
