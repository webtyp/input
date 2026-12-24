package input_test

import (
	"testing"

	"webtyp.com/input"
)

// A free-text field typed by people who write in Spanish takes the accented vowels: an address in Concepción, a search
// for Pérez. A kind that leaves Tilde off rejects them with "character not allowed".
func TestFreeTextKindsAcceptSpanishAccents(t *testing.T) {
	cases := []struct {
		kind  string
		in    input.Input
		value string
	}{
		{"Address", input.Address(), "Avenida Pérez 120, Concepción"},
		{"Search", input.Search(), "pérez"},
		{"Text", input.Text(), "Biobío y Concepción"},
		{"Textarea", input.Textarea(), "Atención médica en Ñuble"},
	}
	for _, c := range cases {
		if err := c.in.Validate(c.value); err != nil {
			t.Errorf("%s().Validate(%q) = %v, want nil", c.kind, c.value, err)
		}
	}
}
