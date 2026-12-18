package input_test

import (
	"testing"

	"webtyp.com/input"
)

func TestFormatNameCapitalisesWordsAndKeepsParticlesLower(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"all lower case", "gloria carrasco molina", "Gloria Carrasco Molina"},
		{"all upper case", "GLORIA CARRASCO MOLINA", "Gloria Carrasco Molina"},
		{"accents", "maría de los ángeles", "María de los Ángeles"},
		{"particle after the first word stays lower", "juan de dios pérez", "Juan de Dios Pérez"},
		{"particle as first word is capitalised", "de la cruz pedro", "De la Cruz Pedro"},
		{"extra spaces around", "  ana  rojas ", "Ana Rojas"},
		{"empty", "", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := input.FormatName(tc.in); got != tc.want {
				t.Errorf("FormatName(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
