// Line is a copy of line y of the screen shown, or, for y below 0, of
// hist, the rows gone off the main screen's top: -1 the last of them,
// -Kept() the first. A row of hist is padded blank to the screen's width.
func (t *Term) Line(y int) []Cell {
	if y >= 0 {
		return slices.Clone(t.lines[y])
	}
	line := make([]Cell, t.cols)
	n := copy(line, t.hist[len(t.hist)+y])
	for x := n; x < t.cols; x++ {
		line[x] = blank
	}
	return line
}
