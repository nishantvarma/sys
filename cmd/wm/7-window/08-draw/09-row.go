// row draws strip k of program p at at, its cursor as it looks now (shaped).
func (v *window) row(on *image.RGBA, p *program, k *strip, at image.Point) {
	for i, r := range k.runs {
		if r.cur != none {
			k.runs[i].cur = v.shaped(p, r.cur, r.cur == beam)
		}
	}
	v.line(on, k, at)
}
