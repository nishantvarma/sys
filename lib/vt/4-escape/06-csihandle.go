// csihandle does what the sequence read says, st's csihandle. MC, the
// printer's sequence, is ignored, for here there is no printer, and so is a
// private sequence st takes for another, as SU does.
func (t *Term) csihandle() {
	c := &t.csi
	switch c.mode[0] {
	case '@': // ICH
		t.insertblank(def(c.arg[0], 1))
	case 'A': // CUU
		t.moveto(t.c.x, t.c.y-def(c.arg[0], 1))
	case 'B', 'e': // CUD, VPR
		t.moveto(t.c.x, t.c.y+def(c.arg[0], 1))
	case 'c': // DA
		if c.arg[0] == 0 {
			t.send([]byte(vtiden), false)
		}
	case 'b': // REP
		if t.lastc != 0 {
			for n := limit(c.arg[0], 1, 65535); n > 0; n-- {
				t.put(t.lastc)
			}
		}
	case 'C', 'a': // CUF, HPR
		t.moveto(t.c.x+def(c.arg[0], 1), t.c.y)
	case 'D': // CUB
		t.moveto(t.c.x-def(c.arg[0], 1), t.c.y)
	case 'E': // CNL
		t.moveto(0, t.c.y+def(c.arg[0], 1))
	case 'F': // CPL
		t.moveto(0, t.c.y-def(c.arg[0], 1))
	case 'g': // TBC
		switch c.arg[0] {
		case 0:
			t.tabs[t.c.x] = false
		case 3:
			clear(t.tabs)
		}
	case 'G', '`': // CHA, HPA
		t.moveto(def(c.arg[0], 1)-1, t.c.y)
	case 'H', 'f': // CUP, HVP
		t.moveato(def(c.arg[1], 1)-1, def(c.arg[0], 1)-1)
	case 'I': // CHT
		t.puttab(def(c.arg[0], 1))
	case 'J': // ED
		switch c.arg[0] {
		case 0: // below
			t.clearregion(t.c.x, t.c.y, t.cols-1, t.c.y)
			if t.c.y < t.rows-1 {
				t.clearregion(0, t.c.y+1, t.cols-1, t.rows-1)
			}
		case 1: // above: st's > 1 leaves line 0 with the cursor on 1
			if t.c.y > 0 {
				t.clearregion(0, 0, t.cols-1, t.c.y-1)
			}
			t.clearregion(0, t.c.y, t.c.x, t.c.y)
		case 2: // all
			t.clearregion(0, 0, t.cols-1, t.rows-1)
		case 3: // hist, xterm's E3
			t.hist, t.back = nil, 0
		}
	case 'K': // EL
		switch c.arg[0] {
		case 0: // right
			t.clearregion(t.c.x, t.c.y, t.cols-1, t.c.y)
		case 1: // left
			t.clearregion(0, t.c.y, t.c.x, t.c.y)
		case 2: // all
			t.clearregion(0, t.c.y, t.cols-1, t.c.y)
		}
	case 'S': // SU
		if !c.priv {
			t.scrollup(t.top, def(c.arg[0], 1), false)
		}
	case 'T': // SD
		t.scrolldown(t.top, def(c.arg[0], 1))
	case 'L': // IL
		t.insertblankline(def(c.arg[0], 1))
	case 'l': // RM
		t.setmode(c.priv, false, c.arg[:c.narg])
	case 'M': // DL
		t.deleteline(def(c.arg[0], 1))
	case 'X': // ECH
		t.clearregion(t.c.x, t.c.y, t.c.x+def(c.arg[0], 1)-1, t.c.y)
	case 'P': // DCH
		t.deletechar(def(c.arg[0], 1))
	case 'Z': // CBT
		t.puttab(-def(c.arg[0], 1))
	case 'd': // VPA
		t.moveato(t.c.x, def(c.arg[0], 1)-1)
	case 'h': // SM
		t.setmode(c.priv, true, c.arg[:c.narg])
	case 'm': // SGR
		t.setattr(c.arg[:c.narg])
	case 'n': // DSR
		switch c.arg[0] {
		case 5: // its status: well
			t.send([]byte("\033[0n"), false)
		case 6: // where the cursor is, CPR
			y, x := t.c.y+1, t.c.x+1
			t.send(fmt.Appendf(nil, "\033[%d;%dR", y, x), false)
		}
	case 'r': // DECSTBM
		if !c.priv {
			top, bot := def(c.arg[0], 1), def(c.arg[1], t.rows)
			t.setscroll(top-1, bot-1)
			t.moveato(0, 0)
		}
	case 's': // DECSC, as ANSI.SYS has it; ?s is xterm's XTSAVE
		if !c.priv {
			t.savecursor()
		}
	case 'u': // DECRC, as ANSI.SYS has it; ?u asks kitty's keys
		if !c.priv {
			t.loadcursor()
		}
	case ' ':
		if c.mode[1] == 'q' && c.arg[0] >= 0 && c.arg[0] <= 7 {
			t.shape = c.arg[0] // DECSCUSR
		}
	}
}
