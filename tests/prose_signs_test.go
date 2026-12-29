package input_test

import (
	"testing"

	"webtyp.com/input"
)

// What people write every day in a free-text field is accepted by the short control and by the long one.
func TestFreeTextKindsAcceptProse(t *testing.T) {
	values := []string{"PA 120/80, sat 95%", "Test (+)", "ok", "Midazolam 2 - 3 mg/ev", "T° 38,5: ¿fiebre?"}
	for name, in := range map[string]input.Input{"Text": input.Text(), "Textarea": input.Textarea()} {
		for _, v := range values {
			if err := in.Validate(v); err != nil {
				t.Errorf("%s().Validate(%q) = %v, want nil", name, v, err)
			}
		}
	}
	if err := input.Textarea().Validate("Peso:\t70 kg"); err != nil {
		t.Errorf("a pasted tab was refused: %v", err)
	}
}

// The signs that could open an HTML tag or an attribute stay refused in both.
func TestFreeTextKindsRefuseHTMLSigns(t *testing.T) {
	for name, in := range map[string]input.Input{"Text": input.Text(), "Textarea": input.Textarea()} {
		for _, sign := range []string{"<", ">", "&", "\"", "'"} {
			if in.Validate("texto "+sign+" texto") == nil {
				t.Errorf("%s accepts %q", name, sign)
			}
		}
	}
}
