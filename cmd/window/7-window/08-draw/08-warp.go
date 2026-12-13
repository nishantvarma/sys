// warp puts the pointer in pane p, a cell and a half in from its corner, once
// the eye has gone there, as sh/warp does for tmux's pane. It does not when
// the pointer is in p already, as a press or a crossing put it there, nor
// while a button is held.
func (v *window) warp(p *pane) {
	in, _, _ := v.under(v.at)
	if p == in || v.buttons != 0 {
		return
	}
	for _, h := range v.hits {
		if h.p == p {
			v.w.Point(h.area.Min.Add(
				image.Pt(v.text.cell*3/2, cellH*3/2)))
		}
	}
}
