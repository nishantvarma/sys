// tile is r drawn to the cell's own edges, so that it meets the one beside it
// and the one under it, as alacritty draws it: a line or a block, U+2500 to
// U+259F. The font draws these to its own line, shorter than a row, which
// leaves a seam between rows. It is nil for any other rune, and for a dashed
// line or a diagonal, which stay the font's.
func (t *typeface) tile(r rune) *bitmap {
	b := &bitmap{top: t.ascent + 1, wide: t.cell, high: t.high,
		cover: make([]uint8, 3*t.cell*t.high)}
	switch {
	case r >= '─' && r <= '╿':
		at := int(r-'─') * len("0000 ")
		a := arms[at : at+4]
		switch {
		case a == "0000":
			return nil
		case r >= '╭' && r <= '╰':
			b.arc(a)
		default:
			b.box(a)
		}
	case r >= '▀' && r <= '▟':
		k := blocks[r-'▀']
		for _, e := range k.parts {
			b.set(b.part(e), k.ink)
		}
	default:
		return nil
	}
	return b
}
