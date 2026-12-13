// lineAt is spot with the line as an index, which is -1 off the lines, as on
// the status line.
func (p *pane) lineAt(x, y int) (int, int) {
	i := p.first + y
	if p.tree == nil || y < 0 || y >= p.high-1 || i >= len(p.rows) {
		return -1, 0
	}
	col := x - gutter + p.off
	r, end := 0, 0 // the runes before col, and the column the last ends at
	for _, c := range []rune(p.rows[i].Text) {
		if end += widthAt(c, end); end > col {
			break
		}
		r++
	}
	return i, r + 1
}
