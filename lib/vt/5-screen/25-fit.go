// fit is lines cut or grown to rows lines of cols cells each, the new
// cells zero, for Resize to blank.
func fit(lines [][]Cell, cols, rows int) [][]Cell {
	out := make([][]Cell, rows)
	for y := range out {
		out[y] = make([]Cell, cols)
		if y < len(lines) {
			copy(out[y], lines[y])
		}
	}
	return out
}
