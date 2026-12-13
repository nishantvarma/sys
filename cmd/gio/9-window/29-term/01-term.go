// term draws a terminal in area, a row of the view, back in hist or live
// (vt.Back), to a strip in st's colours, its marked cells on the selection's
// ground (span), and tells its program the size when that changes
// (vt.Setsize). The cursor is drawn as st draws it, unless the program hid it
// or the view is back: in the shape the program asked for while the terminal
// has the eye, else as an outline.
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
	if p.term.Hidden() || back > 0 {
		return
	}
	x, y := p.term.Cursor()
	at := area.Min.Add(image.Pt(x*cw, y*h))
	r := image.Rectangle{Min: at, Max: at.Add(image.Pt(cw, h))}
	ink := hex(palette.Fore)
	switch shape := p.term.Shape(); {
	case v.s.order[v.s.eye] != p:
		for _, e := range []image.Rectangle{
			{r.Min, image.Pt(r.Max.X, r.Min.Y+1)},
			{image.Pt(r.Min.X, r.Max.Y-1), r.Max},
			{r.Min, image.Pt(r.Min.X+1, r.Max.Y)},
			{image.Pt(r.Max.X-1, r.Min.Y), r.Max},
		} {
			fill(gtx, e, ink)
		}
	case shape == 3 || shape == 4:
		r.Min.Y = r.Max.Y - 2
		fill(gtx, r, ink)
	case shape == 5 || shape == 6:
		beam(gtx, at, h)
	default:
		c := p.term.Line(y)[x]
		k := (&strip{}).add(string(glyph(c)), palette.Back,
			palette.Fore, c.Attr&vt.Bold != 0)
		v.line(gtx, k, at)
	}
}
