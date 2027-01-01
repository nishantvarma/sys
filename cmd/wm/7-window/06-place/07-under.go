// under is the innermost group at a point, of a group and those in it, and the
// program there, which is nil on a tag and on a line. What lies over a tab is
// that tab's, and so is all where one has the whole screen.
func (v *window) under(in *desk.Spot, at image.Point) (on *desk.Spot,
	p *program) {
	o := v.seen(at)
	if over := o != nil && o.over; in.In == nil && (over || v.s.whole) {
		if p = v.s.eye; over {
			p = o.of
		}
		if p == nil {
			return in, nil
		}
		return cmp.Or(in.For(p.run).In, in), p
	}
	on = in
	for _, k := range v.s.order(in) { // the last lies on top
		switch {
		case k.Kids != nil && at.In(v.frame(k)):
			on, p = v.under(k, at)
		case at.In(v.body(k.At)):
			p = v.s.program(k.Run)
		}
	}
	return on, p
}
