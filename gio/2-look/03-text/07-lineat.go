// lineAt is the line, by its index, and the rune a cell of a text shows,
// as spot says them; -1 off the lines, on the status line
func (p *pane) lineAt(x, y int) (int, int) {
	i := p.first + y
	if p.tree == nil || y < 0 || y >= p.high-1 || i >= len(p.rows) {
		return -1, 0
	}
	col := x - gutter + p.off
	r, vis := 0, 0
	for _, c := range []rune(p.rows[i].Text) {
		w := 1
		if c == '\t' {
			w = 4 - vis%4
		}
		if vis+w > col {
			break
		}
		vis += w
		r++
	}
	return i, r + 1
}
