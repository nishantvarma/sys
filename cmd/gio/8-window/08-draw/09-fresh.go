// fresh marks, at its left and for a second, each row of p in area, h high,
// that p's last draw changed (changed).
func (v *window) fresh(gtx layout.Context, p *pane, area image.Rectangle,
	h int) {
	end := p.since.Add(time.Second)
	if p.isText() || len(p.changed) == 0 || !gtx.Now.Before(end) {
		return
	}
	for y := range p.high {
		if p.changed[p.v.At(0, y)] {
			at := area.Min.Add(image.Pt(0, y*h))
			r := image.Rectangle{at, at.Add(image.Pt(3, h))}
			fill(gtx, r, hex(palette.Plus))
		}
	}
	gtx.Execute(op.InvalidateCmd{At: end})
}
