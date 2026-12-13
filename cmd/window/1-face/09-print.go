// print fills on with bg, and draws txt across it from its corner, a cell a
// rune.
func (t *typeface) print(on *image.RGBA, txt string, fg, bg color.NRGBA,
	bold bool) {
	fill(on, on.Rect, bg)
	weight := 0
	if bold {
		weight = 1
	}
	at := on.Rect.Min.Add(image.Pt(0, t.ascent+1))
	for _, r := range txt {
		g := t.glyph(r, weight)
		stamp(on, g, at.Add(image.Pt(g.left, -g.top)), fg, bg)
		at.X += t.cell
	}
}
