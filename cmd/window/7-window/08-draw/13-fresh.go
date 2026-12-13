// fresh marks, at its left and for a second, each row of p in area that p's
// last draw changed (changed).
func (v *window) fresh(on *image.RGBA, p *pane, area image.Rectangle) {
	end := p.since.Add(time.Second)
	if p.isText() || len(p.changed) == 0 || !time.Now().Before(end) {
		return
	}
	for y := range p.high {
		if p.changed[p.v.At(0, y)] {
			at := area.Min.Add(image.Pt(0, y*cellH))
			r := image.Rectangle{at, at.Add(image.Pt(3, cellH))}
			fill(on, r, hex(palette.Plus))
		}
	}
	v.wake(end)
}
