func (t *typeface) glyph(r rune, bold int) *bitmap {
	g, ok := t.cache[bold][r]
	if !ok {
		if g = t.tile(r); g == nil {
			g = t.render(r, bold)
		}
		t.cache[bold][r] = g
	}
	return g
}
