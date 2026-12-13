// cellOf is the cell of pane p that a point is at, counted from p's corner,
// even past p's edge, as for a drag that left p.
func (v *window) cellOf(p *pane, at image.Point) (int, int) {
	for _, x := range v.hits {
		if x.p == p {
			return (at.X - x.area.Min.X) / v.text.cell,
				(at.Y - x.area.Min.Y) / cellH
		}
	}
	return 0, 0
}
