// savecursor keeps the cursor, the screen's own, for loadcursor, st's
// tcursor(CURSOR_SAVE).
func (t *Term) savecursor() {
	t.saved[t.screen()] = t.c
}
