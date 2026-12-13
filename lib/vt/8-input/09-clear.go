// Clear drops hist and the rows above the cursor's, which comes to the top
// with what is on it, as tmux's clear-history after a ctrl-l: a shell's
// prompt stays, and what it typed. On the other screen, whose rows are the
// program's to place, it drops hist alone.
func (t *Term) Clear() {
	if t.mode&modealtscreen == 0 && t.c.y > 0 {
		t.scrollup(0, t.c.y, false)
		t.moveto(t.c.x, 0)
	}
	t.hist, t.back = nil, 0
}
