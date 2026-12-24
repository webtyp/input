package input_test

import (
	"testing"

	"webtyp.com/input"
)

// An icon drawn the way icon sets write them passes; markup that can only be an attack is refused at the field.
func TestSVGKindTakesIconMarkupAndRefusesAttacks(t *testing.T) {
	icon := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
	<path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12z"/><circle cx="12" cy="12" r="3"/><polygon points="1,2 3,4"/></svg>`
	if err := input.SVG().Validate(icon); err != nil {
		t.Fatalf("Validate(icon) = %v, want nil", err)
	}
	for _, bad := range []string{
		`<svg><script>alert(1)</script></svg>`,
		`<svg><a href="https://evil.example"><rect/></a></svg>`,
		`<svg><foreignObject><div/></foreignObject></svg>`,
		`<!DOCTYPE svg [<!ENTITY x "y">]><svg/>`,
		`<svg><rect style="fill:url(https://evil.example/x)"/></svg>`,
	} {
		if err := input.SVG().Validate(bad); err == nil {
			t.Errorf("Validate(%q) = nil, want refused", bad)
		}
	}
}
