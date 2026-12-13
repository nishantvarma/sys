// control is whether r is a control code, C0's or C1's, st's ISCONTROL.
func control(r rune) bool {
	return r < 0x20 || r == 0x7f || c1(r)
}
