// term draws a terminal in area, a row of the view, back in hist or live
// (vt.Back), to a strip in st's colours, its marked cells on the selection's
// ground (span) and the word a click selected underlined (lit). The cursor's
// cell is drawn again on top, unless the program hid it, or keys go to what is
// asked (caret, shaped). A mark at the right edge says where in all its rows
// the view is (wide, thumb).
func (v *window) term(on *image.RGBA, p *pane, area image.Rectangle) {
	cw := v.text.cell
	rev, back := p.term.Reversed(), p.term.Back()
	for y := range p.high {
		from, to := span(p.mark, y-back, p.cols)
		v.line(on, row(p.term.Line(y-back), rev, from, to),
			area.Min.Add(image.Pt(0, y*cellH)))
	}
	if v.selected != nil && v.selected.p == p {
		cur := state.Read(state.Path("cur", "none"))
		if w := v.selected.lit(cur); w != nil {
			foot := image.Pt(w[0].X*cw, (w[0].Y+back+1)*cellH)
			underline(on, area.Min.Add(foot),
				(w[1].X-w[0].X+1)*cw)
		}
	}
	if wide := v.wide(p); wide > 0 {
		from, to := thumb(p.term.Kept(), p.high, back, area.Dy())
		fill(on, image.Rect(area.Max.X-wide, area.Min.Y+from,
			area.Max.X, area.Min.Y+to), hex(palette.Faint))
	}
	if p.term.Hidden() || back > 0 || p.asking {
		return
	}
	x, y := p.term.Cursor()
	from, to := span(p.mark, y, p.cols)
	k := row(p.term.Line(y)[x:x+1], rev, from-x, to-x)
	c, blinks := caret(p.term.Shape())
	k.runs[0].cur = v.shaped(p, c, blinks)
	v.line(on, k, area.Min.Add(image.Pt(x*cw, y*cellH)))
}
