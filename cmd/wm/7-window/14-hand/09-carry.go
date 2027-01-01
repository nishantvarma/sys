// carry is a drag of a tab or a group by its name, or of a group by a blank of
// its tag (not named). It lies loose, and goes with the pointer, a tab half as
// large as it showed, so that its tag has room there, and what is behind it
// shows. A group that a shape pours is only lifted till it is let go, for as
// it came loose the others would close up, and take their tags from under the
// hand: so it meets those where they stood. But by a name it goes to the group
// whose tag that is on (fr move), and a tab stays while that is on the tag
// that it is from.
//
// The desk has whole letters, and what is seen goes by the pixel (group).
func (v *window) carry(h *hand, n *desk.Spot, named bool) act {
	name, corner := "%"+n.Run.Path(), image.Pt(n.At.X, n.At.Y)
	tab := n.In.In != nil
	if tab { // its name is under the pointer then
		corner = image.Pt(h.from.X/v.text.cell-1, h.from.Y/cellH)
	}
	is, seen := n.Run, v.s.screen
	var at image.Point     // the pointer, and as the desk was drawn then
	var to, was *desk.Spot // what that was on, but for this, and this
	return func(d *desk.Desk) (r desk.Run, err error) {
		if v.at != at {
			if tab {
				seen = v.s.screen
			}
			at, to, was = v.at, nil, seen.For(is)
			for _, k := range v.s.order(seen) {
				if k != was && at.In(v.frame(k)) {
					to, _ = v.under(k, at)
				}
			}
		}
		switch r = n.Run; {
		case tab && at.In(v.band(n.In)):
		case named && to != nil && at.In(v.band(to)) &&
			!was.Holds(to.Run):
			r, err = d.Do("move", name+"  %"+to.Run.Path(),
				desk.Run{})
			h.into = to.Run
		case !tab && !n.Hand && v.buttons != 0:
			h.lifts, h.off = r, v.at.Sub(h.from)
		default:
			if !n.Hand {
				r, err = d.Do("loose", name, desk.Run{})
			}
			// its line may have gone by now, or its place
			if g, _ := d.Find("", r); err == nil && g != nil &&
				g.Line.At != nil {
				p, c := *g.Line.At, corner.Add(h.by)
				p.X, p.Y = c.X, c.Y
				if tab {
					p.W = max(40, p.W/2)
					p.H = max(10, p.H/2)
				}
				v.s.raise(r)
				p = p.Within(v.s.desk.Room)
				h.lifts, h.off = r, v.rest(v.at.Sub(h.from))
				if p.X != c.X { // it is at the edge
					h.off.X = 0
				}
				if p.Y != c.Y {
					h.off.Y = 0
				}
				err = d.Put(g.Line.Name, p)
			}
		}
		if err == nil && tab {
			is = r
		}
		return r, err
	}
}
