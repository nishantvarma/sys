// eschandle does what ESC and the rune after it do, st's eschandle, and
// reports whether the sequence is done; false means more of it is to
// come.
func (t *Term) eschandle(r rune) bool {
	switch r {
	case '[':
		t.esc |= esccsi
		return false
	case '#':
		t.esc |= esctest
		return false
	case '%':
		t.esc |= escutf8
		return false
	case 'P', '_', '^', ']', 'k': // DCS, APC, PM, OSC, the old title
		t.strsequence()
		return false
	case 'n', 'o': // LS2, LS3
		t.charset = 2 + int(r-'n')
	case '(', ')', '*', '+': // the set G0 to G3 holds, to come
		t.icharset = int(r - '(')
		t.esc |= escaltcharset
		return false
	case 'D': // IND
		if t.c.y == t.bot {
			t.scrollup(t.top, 1, true)
		} else {
			t.moveto(t.c.x, t.c.y+1)
		}
	case 'E': // NEL
		t.newline(true)
	case 'H': // HTS
		t.tabs[t.c.x] = true
	case 'M': // RI
		if t.c.y == t.top {
			t.scrolldown(t.top, 1)
		} else {
			t.moveto(t.c.x, t.c.y-1)
		}
	case 'Z': // DECID
		t.send([]byte(vtiden), false)
	case 'c': // RIS: st reloads its colours too, and here they are the
		// host's
		t.reset()
		t.mode &^= modehide
	case '=': // DECPAM
		t.mode |= modeappkeypad
	case '>': // DECPNM
		t.mode &^= modeappkeypad
	case '7': // DECSC
		t.savecursor()
	case '8': // DECRC
		t.loadcursor()
	case '\\': // ST
		if t.esc&escstrend != 0 {
			t.strhandle()
		}
	}
	return true
}
