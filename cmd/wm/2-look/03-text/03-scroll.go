// scroll moves the window onto a text, rows by cols, no further than keeps the
// cursor in sight, and shows as much of a short line as fits.
func (p *program) scroll(rows, cols int) {
	line := []rune(p.rows[p.cur].Text)
	x, end := column(line, p.runeAt(p.cur)), column(line, len(line))
	p.first = max(0, min(p.first, p.cur), p.cur-rows+1)
	p.off = max(0, min(p.off, x, end-cols+1), x-cols+1)
}
