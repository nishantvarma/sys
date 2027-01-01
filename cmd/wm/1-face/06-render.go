// render is r as freetype draws it in the font that has it (font): ink, or a
// colour glyph's picture made to fit two columns and a row, its shape kept. It
// is blank when freetype cannot.
func (t *typeface) render(r rune, bold int) *bitmap {
	f := t.font(r, bold)
	if C.glyph(f, C.FT_ULong(r)) != 0 {
		return &bitmap{}
	}
	s := f.glyph
	b := s.bitmap
	left, top := int(s.bitmap_left), int(s.bitmap_top)
	from, pitch := image.Pt(int(b.width), int(b.rows)), int(b.pitch)
	pixels := unsafe.Slice((*uint8)(b.buffer), pitch*from.Y)
	if b.pixel_mode == C.FT_PIXEL_MODE_BGRA {
		w, h := float64(from.X), float64(from.Y)
		k := min(1, float64(2*t.cell)/w, float64(t.high)/h)
		to := image.Pt(int(k*w+0.5), int(k*h+0.5))
		return &bitmap{left: (2*t.cell - to.X) / 2,
			top: int(k*float64(top) + 0.5), wide: to.X, high: to.Y,
			picture: shrink(pixels, pitch, from, to)}
	}
	g := &bitmap{left: left, top: top, wide: from.X / 3, high: from.Y}
	g.cover = make([]uint8, 3*g.wide*g.high)
	for y := range g.high {
		copy(g.cover[3*g.wide*y:], pixels[pitch*y:pitch*y+3*g.wide])
	}
	return g
}
