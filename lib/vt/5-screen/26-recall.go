// recall brings the last n rows of hist back to the main screen's top, as
// tmux does where a pane grows, and what was there goes down with the cursor.
// A view scrolled back holds still.
func (t *Term) recall(n int) {
	for ; n > 0; n-- {
		t.scrolldown(0, 1)
		t.lines[0] = t.Line(-1)
		t.hist = t.hist[:len(t.hist)-1]
		t.gone, t.c.y, t.back = t.gone-1, t.c.y+1, max(0, t.back-1)
	}
}
