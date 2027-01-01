// rest is what a way has beside its whole letters and rows (letters).
func (v *window) rest(p image.Point) image.Point {
	n := v.letters(p)
	return p.Sub(image.Pt(n.X*v.text.cell, n.Y*cellH))
}
