// lineAt is the line at cell at of terminal t as it was written, over the rows
// it wraps on, as st takes one: its first cell and its last. at.Y is a row as
// vt.Line counts it.
func lineAt(t *vt.Term, at image.Point) []image.Point {
	cols, rows := t.Size()
	a, z := at.Y, at.Y
	for a > -t.Kept() && wraps(t.Line(a-1)) {
		a--
	}
	for z < rows-1 && wraps(t.Line(z)) {
		z++
	}
	return []image.Point{image.Pt(0, a), image.Pt(cols-1, z)}
}
