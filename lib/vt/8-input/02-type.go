// Type sends the program a rune typed with mods held, as X and st's
// kpress give it: ctrl makes it a control code, as X makes it, and alt
// puts ESC before one byte, or, in 8-bit mode, sets its high bit.
func (t *Term) Type(r rune, mods Mod) {
	if t.mode&modekbdlock != 0 {
		return
	}
	if mods&Ctrl != 0 {
		r = ctrl(r)
	}
	b := utf8.AppendRune(nil, r)
	if len(b) == 1 && mods&Alt != 0 {
		switch {
		case t.mode&mode8bit == 0:
			b = []byte{033, b[0]}
		case b[0] < 0177:
			b = utf8.AppendRune(nil, rune(b[0])|0x80)
		}
	}
	t.send(b, true)
}
