// report sends the program what the mouse did, st's mousereport, at a
// cell of the screen, as st's evcol and evrow keep one there. A move is
// sent only to a new cell, and only as the program's mode asks: with a
// button held, or with any. A release is sent except in X10's mode and
// for the wheel. The button, the modifiers held and the cell go as SGR's
// numbers or as X10's bytes, which end at column and row 223.
func (t *Term) report(e event, b, x, y int, mods Mod) {
	if t.mode&modemouse == 0 {
		return
	}
	x, y = limit(x, 0, t.cols-1), limit(y, 0, t.rows-1)
	code := 0
	if e == motion {
		if x == t.ox && y == t.oy ||
			t.mode&(modemousemotion|modemousemany) == 0 ||
			t.mode&modemousemotion != 0 && t.buttons == 0 {
			return
		}
		for b = 1; b <= 11 && t.buttons&(1<<(b-1)) == 0; b++ {
		}
		code = 32
	} else if b < 1 || b > 11 || e == release &&
		(t.mode&modemousex10 != 0 || b == 4 || b == 5) {
		return
	}
	t.ox, t.oy = x, y
	switch {
	case t.mode&modemousesgr == 0 && e == release || b == 12:
		code += 3
	case b >= 8:
		code += 128 + b - 8
	case b >= 4:
		code += 64 + b - 4
	default:
		code += b - 1
	}
	if t.mode&modemousex10 == 0 {
		if mods&Shift != 0 {
			code += 4
		}
		if mods&Alt != 0 {
			code += 8
		}
		if mods&Ctrl != 0 {
			code += 16
		}
	}
	switch end := byte('M'); {
	case t.mode&modemousesgr != 0:
		if e == release {
			end = 'm'
		}
		t.send(fmt.Appendf(nil, "\033[<%d;%d;%d%c", code, x+1, y+1,
			end), false)
	case x < 223 && y < 223:
		t.send([]byte{033, '[', 'M', byte(32 + code), byte(32 + x + 1),
			byte(32 + y + 1)}, false)
	}
}
