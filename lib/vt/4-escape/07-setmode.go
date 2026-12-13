// setmode sets each mode in args, or resets it, st's tsetmode: DEC's
// private ones with priv, else ANSI's.
func (t *Term) setmode(priv, set bool, args []int) {
	for _, a := range args {
		if !priv {
			switch a {
			case 2: // KAM
				t.mode = modebit(t.mode, set, modekbdlock)
			case 4: // IRM
				t.mode = modebit(t.mode, set, modeinsert)
			case 12: // SRM: set, the program echoes
				t.mode = modebit(t.mode, !set, modeecho)
			case 20: // LNM
				t.mode = modebit(t.mode, set, modecrlf)
			}
			continue
		}
		switch a {
		case 1: // DECCKM
			t.mode = modebit(t.mode, set, modeappcursor)
		case 5: // DECSCNM
			t.mode = modebit(t.mode, set, modereverse)
		case 6: // DECOM
			if set {
				t.c.state |= cursororigin
			} else {
				t.c.state &^= cursororigin
			}
			t.moveato(0, 0)
		case 7: // DECAWM
			t.mode = modebit(t.mode, set, modewrap)
		case 25: // DECTCEM
			t.mode = modebit(t.mode, !set, modehide)
		case 9: // X10's mouse
			t.mode = modebit(t.mode&^modemouse, set, modemousex10)
		case 1000: // a press, a release
			t.mode = modebit(t.mode&^modemouse, set, modemousebtn)
		case 1002: // and a move with a button held
			t.mode = modebit(t.mode&^modemouse, set,
				modemousemotion)
		case 1003: // and any move
			t.mode = modebit(t.mode&^modemouse, set, modemousemany)
		case 1004: // focus gained and lost
			t.mode = modebit(t.mode, set, modefocus)
		case 1006: // the mouse in SGR's numbers
			t.mode = modebit(t.mode, set, modemousesgr)
		case 1034: // alt sets the high bit
			t.mode = modebit(t.mode, set, mode8bit)
		case 1049: // the other screen, and the cursor kept, xterm's
			if set {
				t.savecursor()
			} else {
				t.loadcursor()
			}
			fallthrough
		case 47, 1047: // the other screen
			alt := t.mode&modealtscreen != 0
			if alt {
				t.clearregion(0, 0, t.cols-1, t.rows-1)
			}
			if set != alt { // the view live: hist is the main's
				t.swapscreen()
				t.back = 0
			}
			if a != 1049 {
				break
			}
			fallthrough
		case 1048: // the cursor kept
			if set {
				t.savecursor()
			} else {
				t.loadcursor()
			}
		case 2004: // bracketed paste
			t.mode = modebit(t.mode, set, modebrcktpaste)
		}
	}
}
