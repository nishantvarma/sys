// cellOf is the cell of pane p a point is at, counted from its corner,
// in the cells it was drawn in, though it be past p's edge, as a drag
// that left it is
func (v *window) cellOf(p *pane, at image.Point) (int, int) {
	for _, x := range v.hits {
		if x.p == p {
			return (at.X - x.area.Min.X) / x.cw,
				(at.Y - x.area.Min.Y) / x.h
		}
	}
	return 0, 0
}
