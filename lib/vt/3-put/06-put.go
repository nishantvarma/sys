// put takes a rune the program wrote, st's tputc: into a string under
// way, as a control code's act, as part of a sequence, or on the screen
// at the cursor, which it moves on.
func (t *Term) put(r rune) {
	ctl := control(r)
	width := 1
	if r >= 127 && t.mode&modeutf8 != 0 && !ctl {
		width = widths.RuneWidth(r)
	}
	// a string takes every rune up to its end, which only these make
	if t.esc&escstr != 0 {
		if r != '\a' && r != 030 && r != 032 && r != 033 && !c1(r) {
			if len(t.str) < 32 {
				t.str = append(t.str, r)
			}
			return
		}
		t.esc &^= escstart | escstr
		t.esc |= escstrend
	}
	// a control code acts at once, though it comes in a sequence
	if ctl {
		if t.mode&modeutf8 != 0 && c1(r) {
			return
		}
		t.controlcode(byte(r))
		if t.esc == 0 {
			t.lastc = 0
		}
		return
	}
	if t.esc&escstart != 0 {
		switch {
		case t.esc&esccsi != 0:
			t.csi.buf = append(t.csi.buf, byte(r))
			full := len(t.csi.buf) >= escbufsiz-1
			if r >= 0x40 && r <= 0x7e || full {
				t.esc = 0
				t.csiparse()
				t.csihandle()
			}
			return
		case t.esc&escutf8 != 0:
			t.defutf8(r)
		case t.esc&escaltcharset != 0:
			t.deftran(r)
		case t.esc&esctest != 0:
			t.dectest(r)
		default:
			if !t.eschandle(r) {
				return
			}
		}
		t.esc = 0
		return
	}
	line := t.lines[t.c.y]
	if t.mode&modewrap != 0 && t.c.state&cursorwrapnext != 0 {
		line[t.cols-1].Attr |= Wrap
		t.newline(true)
		line = t.lines[t.c.y]
	}
	if t.mode&modeinsert != 0 && t.c.x+width < t.cols {
		copy(line[t.c.x+width:], line[t.c.x:t.cols-width])
		line[t.c.x].Attr &^= Wide
	}
	if t.c.x+width > t.cols {
		if t.mode&modewrap != 0 {
			t.newline(true)
		} else {
			t.moveto(t.cols-width, t.c.y)
		}
		line = t.lines[t.c.y]
	}
	t.setchar(r, t.c.attr, t.c.x, t.c.y)
	t.lastc = r
	if width == 2 {
		line[t.c.x].Attr |= Wide
		if x := t.c.x + 1; x < t.cols {
			if line[x].Attr == Wide && x+1 < t.cols {
				line[x+1].Rune = ' '
				line[x+1].Attr &^= Wdummy
			}
			line[x].Rune, line[x].Attr = 0, Wdummy
		}
	}
	if t.c.x+width < t.cols {
		t.moveto(t.c.x+width, t.c.y)
	} else {
		t.c.state |= cursorwrapnext
	}
}
