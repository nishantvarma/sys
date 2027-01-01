// fresh marks, at its left and for a second, each row of p that p's last draw
// changed (changed).
func (v *window) fresh(on *image.RGBA, p *program) {
	end := p.since.Add(time.Second)
	if p.isText() || len(p.changed) == 0 || !time.Now().Before(end) {
		return
	}
	for y := range p.high {
		if p.changed[p.v.At(0, y)] {
			at := on.Rect.Min.Add(image.Pt(0, y*cellH))
			r := image.Rectangle{at, at.Add(image.Pt(3, cellH))}
			fill(on, r, hex(look.Plus))
		}
	}
	v.wake(end)
}
