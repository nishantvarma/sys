// at returns the index of the line the cell at x, y shows, and the rune
// there counted from 1, one past the last for a cell past the line's end.
// x and y count from 1. The index is -1 for the status line, or before a
// draw.
func (v *term) at(x, y int) (int, int) {
	n := v.last
	_, h := v.t.Size()
	if n == nil || len(n.Kids) == 0 || y < 1 || y >= h {
		return -1, 0
	}
	i := min(v.top+y-1, len(n.Kids)-1)
	line := []rune(n.Kids[i].Text)
	col := x - 1 - gutter + v.off // the visual column
	end := 0                      // the column rune r ends before
	for r, c := range line {
		_, n := tty.Shown(c, end)
		if end += n; end > col {
			return i, r + 1
		}
	}
	return i, len(line) + 1
}
