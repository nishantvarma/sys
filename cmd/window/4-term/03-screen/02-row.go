// row is a terminal's line as a strip, in st's colours, on a screen reversed
// when rev, its cells from up to to on the selection's ground (span). The
// blank a wide rune covers is the strip's to put (strip.put).
func row(cells []vt.Cell, rev bool, from, to int) *strip {
	k := &strip{}
	for i, c := range cells {
		if i > 0 && cells[i-1].Attr&vt.Wide != 0 &&
			c.Attr&vt.Wdummy != 0 {
			continue
		}
		fg, bg := colours(c, rev)
		if from <= i && i < to {
			bg = palette.Selection
		}
		k.put(run{text: string(glyph(c)), fg: fg, bg: bg,
			bold:      c.Attr&vt.Bold != 0,
			underline: c.Attr&vt.Underline != 0})
	}
	return k
}
