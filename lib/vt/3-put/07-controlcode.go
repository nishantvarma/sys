// controlcode does what control code c does, st's tcontrolcode. A string
// under way ends at any but the ones that return here.
func (t *Term) controlcode(c byte) {
	switch c {
	case '\t':
		t.puttab(1)
		return
	case '\b':
		t.moveto(t.c.x-1, t.c.y)
		return
	case '\r':
		t.moveto(0, t.c.y)
		return
	case '\f', '\v', '\n':
		t.newline(t.mode&modecrlf != 0)
		return
	case '\a':
		// BEL ends a string as ST does, xterm's way; the bell is the
		// host's to ring (Rang)
		if t.esc&escstrend != 0 {
			t.strhandle()
		} else {
			t.rang = true
		}
	case 033:
		t.csi = csi{}
		t.esc &^= esccsi | escaltcharset | esctest
		t.esc |= escstart
		return
	case 016, 017: // SO and SI: G1 shown, or G0
		t.charset = 1 - int(c-016)
		return
	case 032: // SUB
		t.setchar('?', t.c.attr, t.c.x, t.c.y)
		t.csi = csi{}
	case 030: // CAN
		t.csi = csi{}
	case 005, 000, 021, 023, 0177: // ENQ, NUL, XON, XOFF, DEL
		return
	case 0x85: // NEL
		t.newline(true)
	case 0x88: // HTS
		t.tabs[t.c.x] = true
	case 0x9a: // DECID
		t.send([]byte(vtiden), false)
	case 0x90, 0x9d, 0x9e, 0x9f: // DCS, OSC, PM, APC
		t.strsequence()
		return
	}
	t.esc &^= escstrend | escstr
}
