// moveto moves the cursor to x, y, kept on the screen, or in origin mode
// in the scroll region, st's tmoveto; the next rune no longer wraps
// first.
func (t *Term) moveto(x, y int) {
	miny, maxy := 0, t.rows-1
	if t.c.state&cursororigin != 0 {
		miny, maxy = t.top, t.bot
	}
	t.c.state &^= cursorwrapnext
	t.c.x = limit(x, 0, t.cols-1)
	t.c.y = limit(y, miny, maxy)
}
