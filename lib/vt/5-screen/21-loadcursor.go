// loadcursor brings back the cursor the screen kept, st's
// tcursor(CURSOR_LOAD).
func (t *Term) loadcursor() {
	c := t.saved[t.screen()]
	t.c = c
	t.moveto(c.x, c.y)
}
