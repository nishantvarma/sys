// extent is how much a terminal holds: as many columns as its widest row has,
// and its rows, to the last that says something or has the cursor.
func extent(t *vt.Term) (cols, rows int) {
	above := t.Above()
	_, high := t.Size()
	_, last := t.Cursor()
	for y := -above; y < high; y++ {
		text := textOf([]*strip{row(t.Line(y), false, 0, 0)})
		if n := len([]rune(text)); n > 0 {
			cols, last = max(cols, n), max(last, y)
		}
	}
	return cols, above + last + 1
}
