package input

import "webtyp.com/fmt"

// nameSeparator splits a person's name into words.
const nameSeparator = " "

// FormatName is the one way a person's name is SHOWN: every word starts with a capital and the rest is lower case
// ("gloria carrasco molina" → "Gloria Carrasco Molina"), except the particles that join Spanish names, which stay in
// lower case after the first word ("maría de los ángeles" → "María de los Ángeles"). Names are stored as they were typed;
// this is for display only.
//
// Example: input.FormatName("juan de dios pérez") // "Juan de Dios Pérez"
func FormatName(value string) string {
	var words []string
	for _, w := range fmt.Split(fmt.Convert(value).Capitalize().String(), nameSeparator) {
		if w == "" {
			continue // a doubled space is not a word
		}
		if lower := fmt.Convert(w).ToLower().String(); len(words) > 0 && isNameParticle(lower) {
			w = lower
		}
		words = append(words, w)
	}
	return fmt.JoinSlice(words, nameSeparator)
}

// isNameParticle tells the words that join the parts of a Spanish name and are not capitalised.
func isNameParticle(word string) bool {
	switch word {
	case "de", "del", "la", "las", "los", "y", "e":
		return true
	}
	return false
}
