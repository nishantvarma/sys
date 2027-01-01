// body is where the program of a tab is drawn, which is all of its place.
func (v *window) body(p desk.Place) image.Rectangle {
	x, y := v.text.cell, cellH
	return image.Rect(p.X*x, p.Y*y, (p.X+p.W)*x, (p.Y+p.H)*y)
}
