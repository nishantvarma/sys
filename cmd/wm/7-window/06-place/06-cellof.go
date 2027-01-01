// cellOf is the cell of program p that a point is at, counted from p's corner,
// even past p's edge, as for a drag that left p.
func (v *window) cellOf(p *program, at image.Point) (x, y int) {
	at = at.Sub(v.bodyOf(p).Min)
	return at.X / v.text.cell, at.Y / cellH
}
