// swapscreen shows the other screen, st's tswapscreen.
func (t *Term) swapscreen() {
	t.lines, t.alt = t.alt, t.lines
	t.mode ^= modealtscreen
}
