// row is a terminal's line as a strip, its cells in st's colours, an
// underlined one a run of its own
func row(cells []vt.Cell, rev bool) *strip {
	k := &strip{}
	for _, c := range cells {
		fg, bg := colours(c, rev)
		k.put(run{text: string(glyph(c)), fg: fg, bg: bg,
			bold:      c.Attr&vt.Bold != 0,
			underline: c.Attr&vt.Underline != 0})
	}
	return k
}
