// under is the pane at a point, and the cell there, counted from its
// corner, in the cells it was drawn in
func (v *window) under(at image.Point) (*pane, int, int, bool) {
	for _, x := range v.hits {
		if at.In(x.area) {
			cx, cy := v.cellOf(x.p, at)
			return x.p, cx, cy, true
		}
	}
	return nil, 0, 0, false
}
