// Mousing is whether the mouse, with mods held, is the program's: it
// took the mouse, and shift, st's forcemousemod, does not keep it. A
// press, a release, a move and the wheel then go to it (Press).
func (t *Term) Mousing(mods Mod) bool {
	return t.mode&modemouse != 0 && mods&Shift == 0
}
