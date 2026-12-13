// under is the pane at a point, or nil, and the cell there (cellOf).
func (v *window) under(at image.Point) (*pane, int, int) {
	for _, x := range v.hits {
		if at.In(x.area) {
			cx, cy := v.cellOf(x.p, at)
			return x.p, cx, cy
		}
	}
	return nil, 0, 0
}
