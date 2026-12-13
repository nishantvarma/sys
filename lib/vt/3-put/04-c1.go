// c1 is whether r is a C1 control code, st's ISCONTROLC1.
func c1(r rune) bool {
	return r >= 0x80 && r <= 0x9f
}
