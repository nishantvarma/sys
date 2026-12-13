// dectest is ESC # and its digit, st's tdectest: 8 fills the screen
// with E, DECALN.
func (t *Term) dectest(r rune) {
	if r != '8' {
		return
	}
	for x := range t.cols {
		for y := range t.rows {
			t.setchar('E', t.c.attr, x, y)
		}
	}
}
