// Move is a move of the mouse to cell x, y, as Press has it.
func (t *Term) Move(x, y int, mods Mod) {
	t.report(motion, 0, x, y, mods)
}
