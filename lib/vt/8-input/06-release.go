// Release is a release of mouse button b at cell x, y, as Press has it.
func (t *Term) Release(b, x, y int, mods Mod) {
	if b >= 1 && b <= 11 {
		t.buttons &^= 1 << (b - 1)
	}
	t.report(release, b, x, y, mods)
}
