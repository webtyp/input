package input

type svgMarkup struct{ Base }

// SVG creates a textarea for the markup of a small drawing — a specialty's icon — that an app keeps in its database
// and shows as an image. It admits the characters SVG is written with and refuses what only an attack needs: a
// script, a link to elsewhere, an entity or a CSS url(). It does not make the markup safe to put in a page: the app
// still cleans it (webtyp.com/svg/sanitize) and shows it as an <img>, where an SVG never runs anything.
//
//	{Name: "icon", Type: input.SVG(), Label: "Icon (SVG)", OmitEmpty: true}
func SVG() Input {
	s := &svgMarkup{}
	s.Letters = true
	s.Numbers = true
	s.Spaces = true
	s.BreakLine = true
	s.Tab = true
	s.Extra = []rune{'<', '>', '/', '=', '"', '\'', '.', ',', '-', ':', ';', '#', '(', ')', '%', '_', '+'}
	s.NotAllowed = []string{"script", "href", "foreignObject", "<!", "&", "url("}
	s.Minimum = 10
	s.Maximum = 8000
	s.FullWidth = true
	s.InitBase("", "", "textarea")
	return s
}

// Clone creates a new SVG input with the given parentID and name.
func (s *svgMarkup) Clone(parentID, name string) Input {
	c := *s
	c.InitBase(parentID, name, "textarea")
	return &c
}
