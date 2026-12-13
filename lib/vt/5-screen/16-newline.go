// newline moves the cursor down a line, the scroll region scrolling at
// its bottom, and to the first column with first, st's tnewline.
func (t *Term) newline(first bool) {
	y := t.c.y
	if y == t.bot {
		t.scrollup(t.top, 1, true)
	} else {
		y++
	}
	x := t.c.x
	if first {
		x = 0
	}
	t.moveto(x, y)
}
