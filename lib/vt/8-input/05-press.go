// Press is a press of mouse button b at cell x, y with mods held: 1 to
// 3 left, middle and right, 4 and 5 the wheel up and down, 6 and 7 left
// and right, 8 to 11 more. It goes to a program that took the mouse, as
// st's mousereport sends it; whether the host hands it on is Mousing.
func (t *Term) Press(b, x, y int, mods Mod) {
	if b >= 1 && b <= 11 {
		t.buttons |= 1 << (b - 1)
	}
	t.report(press, b, x, y, mods)
}
