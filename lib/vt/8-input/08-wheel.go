// Wheel is a turn of the wheel at cell x, y, up or down, as st with its
// scrollback patch for the mouse takes one: to the program, when the
// mouse is its (Mousing), a press of button 4 or 5, which no release
// follows; on the main screen, three rows of the view (Scroll); else what
// st's mouse shortcuts, config.h's mshortcuts, send: a page with shift
// alone, for st matches a shortcut's modifiers exactly, and ^Y or ^E with
// any others, which less scrolls by.
func (t *Term) Wheel(up bool, x, y int, mods Mod) {
	b, rows := 5, -3
	if up {
		b, rows = 4, 3
	}
	switch {
	case t.Mousing(mods):
		t.Press(b, x, y, mods)
		t.buttons &^= 1 << (b - 1)
	case t.mode&modealtscreen == 0:
		t.Scroll(rows)
	case mods == Shift && up:
		t.send([]byte("\033[5;2~"), true)
	case mods == Shift:
		t.send([]byte("\033[6;2~"), true)
	case up:
		t.send([]byte("\031"), true)
	default:
		t.send([]byte("\005"), true)
	}
}
