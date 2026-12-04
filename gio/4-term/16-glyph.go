// glyph is the rune a cell shows: a blank for one a wide rune covers, for
// a strip holds a rune a column
func glyph(c vt.Cell) rune {
	if c.Attr&vt.Wdummy != 0 || c.Rune == 0 {
		return ' '
	}
	return c.Rune
}
