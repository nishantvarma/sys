// render is ed's screen, w by h: a string per row, the lines and then the
// status, and the escapes that put the cursor and shape it.
func (v *term) render(
	n *outline.Node,
	status string,
	state []string,
	w, h int,
) ([]string, string) {
	line, col := cursor(n)
	body := max(1, h-1)
	v.scroll(n, line, col, body, max(1, w-gutter))
	rows := make([]string, 0, body+1)
	for r := range body {
		if i := v.top + r; i < len(n.Kids) {
			rows = append(rows, v.paintLine(n.Kids[i], w))
		} else {
			rows = append(rows, blank(w))
		}
	}
	rows = append(rows, statusLine(n, state, status, line, col, w))
	// scroll has already put the cursor's column inside the window
	x := visualCol([]rune(n.Kids[line].Text), col) - v.off + gutter
	return rows, tty.Goto(line-v.top+1, x+1) + tty.Cnorm +
		cursorShape(state[0])
}
