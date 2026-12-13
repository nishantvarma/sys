// ctrl is r typed with ctrl held, as X's XLookupString makes it: @ to ~
// and the space their control codes, 2 NUL, 3 to 7 ESC to US, 8 DEL and
// / US.
func ctrl(r rune) rune {
	switch {
	case r >= '@' && r < 0177 || r == ' ':
		return r & 0x1f
	case r == '2':
		return 0
	case r >= '3' && r <= '7':
		return r - ('3' - 033)
	case r == '8':
		return 0177
	case r == '/':
		return '_' & 0x1f
	}
	return r
}
