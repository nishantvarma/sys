// Resize makes the terminal cols by rows, st's tresize: lines the cursor
// would fall off the bottom of slide up, the main screen's kept (keep), and
// come back where there is room again (recall); lines are cut or grown at
// their ends, the new room blank; tab stops go on past the old end; and the
// whole screen is the scroll region. A size short of 1 by 1 is ignored, as st
// ignores it.
func (t *Term) Resize(cols, rows int) {
	if cols < 1 || rows < 1 {
		return
	}
	more := rows - t.rows
	minrow, mincol := min(rows, t.rows), min(cols, t.cols)
	if n := t.c.y - rows + 1; n > 0 {
		main := t.lines
		if t.mode&modealtscreen != 0 {
			main = t.alt
		}
		for _, line := range main[:n] {
			t.keep(line)
		}
		t.lines, t.alt = t.lines[n:], t.alt[n:]
	}
	t.lines, t.alt = fit(t.lines, cols, rows), fit(t.alt, cols, rows)
	tabs := make([]bool, cols)
	copy(tabs, t.tabs)
	if cols > t.cols {
		x := t.cols - 1
		for x > 0 && !tabs[x] {
			x--
		}
		for x += tabspaces; x < cols; x += tabspaces {
			tabs[x] = true
		}
	}
	t.tabs = tabs
	t.cols, t.rows = cols, rows
	t.setscroll(0, rows-1)
	t.moveto(t.c.x, t.c.y)
	c := t.c
	for range 2 {
		if mincol < cols && minrow > 0 {
			t.clearregion(mincol, 0, cols-1, minrow-1)
		}
		if minrow < rows {
			t.clearregion(0, minrow, cols-1, rows-1)
		}
		t.swapscreen()
		t.loadcursor()
	}
	t.c = c
	t.recall(min(more, t.Above()))
}
