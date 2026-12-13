// scroll moves the window, rows by cols, no more than keeps the cursor, at col
// of line, in it.
func (v *term) scroll(n *outline.Node, line, col, rows, cols int) {
	v.top = max(0, line-rows+1, min(v.top, line))
	ln := []rune(n.Kids[line].Text)
	x, end := visualCol(ln, col), visualCol(ln, len(ln))
	v.off = max(x-cols+1, min(v.off, x))
	// a short line has nothing to its right, so off moves back to show as
	// much of it as fits
	v.off = min(v.off, max(0, end-cols+1))
}
