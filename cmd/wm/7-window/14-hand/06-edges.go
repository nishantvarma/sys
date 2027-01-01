// edges are those at a point that the hand sizes by, two at a corner: what is
// between two that a shape pours, or no more than 4 pixels off the line around
// a group placed by hand. They are the desk's, or those of the group in that
// the hand placed over them.
func (v *window) edges(at image.Point) (in *desk.Spot, out []desk.Edge) {
	in = v.s.screen
	for _, k := range v.s.order(in) { // the last lies on top
		if k.Hand && at.In(v.frame(k).Inset(-4)) {
			in = k
		}
	}
	for _, e := range in.Edges {
		if at.In(v.around(e.At)) {
			out = append(out, e)
		}
	}
	return in, out
}
