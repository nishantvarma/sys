func (t *typeface) glyph(r rune, bold int) *bitmap {
	if g, ok := t.cache[bold][r]; ok {
		return g
	}
	g := &bitmap{}
	f := t.font(r, bold)
	if C.glyph(f, C.FT_ULong(r)) == 0 {
		s := f.glyph
		b := s.bitmap
		g.left, g.top = int(s.bitmap_left), int(s.bitmap_top)
		g.wide, g.high = int(b.width)/3, int(b.rows)
		g.cover = make([]uint8, 3*g.wide*g.high)
		for y := 0; y < g.high; y++ {
			row := unsafe.Add(
				unsafe.Pointer(b.buffer),
				y*int(b.pitch),
			)
			copy(
				g.cover[3*g.wide*y:],
				unsafe.Slice((*uint8)(row), 3*g.wide),
			)
		}
	}
	t.cache[bold][r] = g
	return g
}
