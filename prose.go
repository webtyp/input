package input

// proseSigns are the signs a person writes in a sentence: "120/80", "(+)", "95%", "2-3 times", "38°". One set for every
// free-text control, so a value one of them takes is never refused by the other. The HTML-dangerous signs (<, >, &, ", ')
// stay out: that is the security contract of model.Permitted.
var proseSigns = []rune{
	'.', ',', ';', ':', '-', '_', '(', ')', '[', ']', '/', '+', '=', '*', '%', '$', '#', '|',
	'!', '¡', '?', '¿', '°', 'º', 'ª', '–', '—', '«', '»',
}
