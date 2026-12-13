func (t *typeface) glyph(r rune, bold int) *bitmap {
	if g, ok := t.cache[bold][r]; ok {
		return g
	}
	if g := t.tile(r); g != nil {
		t.cache[bold][r] = g
		return g
	}
	g := &bitmap{}
	f := t.font(r, bold)
	if C.glyph(f, C.FT_ULong(r)) == 0 {
		s := f.glyph
		b := s.bitmap
		g.left, g.top = int(s.bitmap_left), int(s.bitmap_top)
		pitch := int(b.pitch)
		pixels := unsafe.Slice((*uint8)(b.buffer), pitch*int(b.rows))
		if b.pixel_mode == C.FT_PIXEL_MODE_BGRA {
			// a picture fits two columns and a row, shape kept
			from := image.Pt(int(b.width), int(b.rows))
			w, h := float64(from.X), float64(from.Y)
			k := min(1, float64(2*t.cell)/w, float64(t.high)/h)
			to := image.Pt(int(k*w+0.5), int(k*h+0.5))
			g.picture = shrink(pixels, pitch, from, to)
			g.left = (2*t.cell - to.X) / 2
			g.top = int(k*float64(g.top) + 0.5)
			g.wide, g.high = to.X, to.Y
		} else {
			g.wide, g.high = int(b.width)/3, int(b.rows)
			g.cover = make([]uint8, 3*g.wide*g.high)
			for y := range g.high {
				copy(g.cover[3*g.wide*y:],
					pixels[pitch*y:pitch*y+3*g.wide])
			}
		}
	}
	t.cache[bold][r] = g
	return g
}
