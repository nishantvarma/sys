// term draws a terminal in area, a row of the view, back in hist or live
// (vt.Back), to a strip in st's colours, its marked cells on the selection's
// ground (span) and the word a click took underlined (lit), and tells its
// program the size when that changes (vt.Setsize). The cursor's cell is drawn
// again on top, unless the program hid it (caret, shaped). While the view is
// back, a mark at the right edge says where in all its rows it is (thumb).
func (v *window) term(gtx layout.Context, p *pane, area image.Rectangle) {
	cols, rows, cw, h := v.cells(gtx, area)
	v.hits = append(v.hits, hit{area, p, cw, h})
	if cols != p.cols || rows != p.high {
		p.cols, p.high = cols, rows
		p.term.Resize(cols, rows)
		vt.Setsize(p.pty, cols, rows)
	}
	rev, back := p.term.Reversed(), p.term.Back()
	for y := range rows {
		at := area.Min.Add(image.Pt(0, y*h))
		from, to := span(p.mark, y-back, cols)
		v.line(gtx, row(p.term.Line(y-back), rev, from, to), at)
	}
	if v.took != nil && v.took.p == p {
		cur := state.Read(state.Path("cur", "none"))
		if w := v.took.lit(cur); w != nil {
			foot := image.Pt(w[0].X*cw, (w[0].Y+back+1)*h)
			underline(gtx, area.Min.Add(foot),
				(w[1].X-w[0].X+1)*cw)
		}
	}
	if back > 0 {
		from, to := thumb(p.term.Kept(), rows, back, area.Dy())
		fill(gtx, image.Rect(area.Max.X-3, area.Min.Y+from,
			area.Max.X, area.Min.Y+to), hex(palette.Faint))
	}
	if p.term.Hidden() || back > 0 {
		return
	}
	x, y := p.term.Cursor()
	from, to := span(p.mark, y, cols)
	k := row(p.term.Line(y)[x:x+1], rev, from-x, to-x)
	c, blinks := caret(p.term.Shape())
	k.runs[0].cur = v.shaped(gtx, p, c, blinks)
	v.line(gtx, k, area.Min.Add(image.Pt(x*cw, y*h)))
}
