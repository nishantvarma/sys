// Class is what r is to a word: a Blank, a Letter or a Mark, so that
// x.y is three words and x_y one. Every text in sys steps words by it.
func Class(r rune) int {
	switch {
	case unicode.IsSpace(r):
		return Blank
	case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_':
		return Letter
	}
	return Mark
}
