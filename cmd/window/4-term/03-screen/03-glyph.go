// glyph is the rune a cell shows: a blank where a wide rune covers it, for a
// strip holds one rune per column.
func glyph(c vt.Cell) rune {
	if c.Attr&vt.Wdummy != 0 || c.Rune == 0 {
		return ' '
	}
	return c.Rune
}
