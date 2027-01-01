// letters is a point, or a way, in letters and rows, each to the nearest.
func (v *window) letters(p image.Point) image.Point {
	near := func(n, unit int) int {
		return int(math.Round(float64(n) / float64(unit)))
	}
	return image.Pt(near(p.X, v.text.cell), near(p.Y, cellH))
}
