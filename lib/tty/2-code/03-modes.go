// These are the modes a program may ask for (Open).
var (
	// Focus has KFocus and KBlur arrive as the pane gains and loses it:
	// CSI I and CSI O.
	Focus = Mode{"\x1b[?1004h", "\x1b[?1004l"}
	// Keys has the cursor keys and keypad in application mode, as
	// terminfo's smkx asks: st then sends home, end and delete as xterm
	// does, modifiers included, and else some as its own sequences.
	Keys = Mode{"\x1b[?1h\x1b=", "\x1b[?1l\x1b>"}
	// Mouse has KMouse and KMouseUp arrive, in SGR's form: a press, a move
	// with a button held, and a release.
	Mouse = Mode{"\x1b[?1000h\x1b[?1002h\x1b[?1006h",
		"\x1b[?1006l\x1b[?1002l\x1b[?1000l"}
	// Paste has a paste arrive as one key, KPaste, and never as the keys
	// its letters name: the terminal wraps it in 200~ and 201~.
	Paste = Mode{"\x1b[?2004h", "\x1b[?2004l"}
	// Shape puts back the cursor's shape, which a frame sets (Frame).
	Shape = Mode{"", "\x1b[0 q"}
)
