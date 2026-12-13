// cellOf is the cell of pane p that a point is at, counted from p's corner in
// the cells it was drawn in, even past p's edge, as for a drag that left p.
func (v *window) cellOf(p *pane, at image.Point) (int, int) {
	for _, x := range v.hits {
		if x.p == p {
			return (at.X - x.area.Min.X) / x.cw,
				(at.Y - x.area.Min.Y) / x.h
		}
	}
	return 0, 0
}
