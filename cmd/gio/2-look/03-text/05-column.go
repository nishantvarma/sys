func (p *pane) column(i int) int {
	col, at := 0, p.runeAt(i)
	for j, c := range []rune(p.rows[i].Text) {
		if j == at {
			break
		}
		if c == '\t' {
			col += 4 - col%4
		} else {
			col += max(1, tty.Width(string(c)))
		}
	}
	return col
}
