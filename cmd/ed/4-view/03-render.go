// render is ed's screen, w by h: a string per row, the lines and then the
// status, and the escapes that put the cursor and shape it.
func (v *term) render(
	n *outline.Node,
	status string,
	state []string,
	w, h int,
) ([]string, string) {
	line := curLine(n)
	body := max(1, h-1)
	v.scroll(n, line, body, max(1, w-gutter))
	rows := make([]string, 0, body+1)
	for r := 0; r < body; r++ {
		idx := v.top + r
		if idx >= len(n.Kids) {
			rows = append(rows, blank(w))
			continue
		}
		rows = append(rows, v.paintLine(n.Kids[idx], w))
	}
	cur := n.Kids[line]
	col := cursorCol(cur)
	rows = append(rows, statusLine(n, state, status, line, col, w))
	// scroll has already put the cursor's column inside the window
	row := line - v.top + 1
	x := gutter + visualCol([]rune(cur.Text), col) - v.off + 1
	return rows, tty.Goto(row, x) + tty.Cnorm + cursorShape(state[0])
}
