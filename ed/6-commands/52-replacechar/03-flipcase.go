// flipCase is ~: each letter the selection covers turned to its other
// case.
func (e *editor) flipCase() {
	e.mapSel(func(r rune) rune {
		if unicode.IsUpper(r) {
			return unicode.ToLower(r)
		}
		return unicode.ToUpper(r)
	})
}
