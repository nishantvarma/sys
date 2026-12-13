// setchar puts r at x, y with attr's attributes, st's tsetchar: in DEC's
// graphics r becomes its line or corner, and a wide rune it lands on half
// of is blanked whole.
func (t *Term) setchar(r rune, attr Cell, x, y int) {
	if t.trantbl[t.charset] == csgraphic0 && r >= 0x41 && r <= 0x7e &&
		graphic0[r-0x41] != 0 {
		r = graphic0[r-0x41]
	}
	line := t.lines[y]
	if line[x].Attr&Wide != 0 {
		if x+1 < t.cols {
			line[x+1].Rune = ' '
			line[x+1].Attr &^= Wdummy
		}
	} else if line[x].Attr&Wdummy != 0 && x > 0 {
		// st writes to x-1 though a DCH slid the covered cell to
		// column 0, and there is no x-1: undefined in C, a panic in Go
		line[x-1].Rune = ' '
		line[x-1].Attr &^= Wide
	}
	attr.Rune = r
	line[x] = attr
}
