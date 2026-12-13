// These are the escape codes a view paints with. They do no I/O and
// keep no state.

const (
	// terminfo's home, el, civis and cnorm.
	Home   = "\x1b[H"
	ClrEol = "\x1b[K"
	Civis  = "\x1b[?25l"
	Cnorm  = "\x1b[?25h"
	// DECSCUSR cursor shapes. CurReset restores the terminal's default.
	CurBlock = "\x1b[2 q"
	CurBeam  = "\x1b[6 q"
	CurReset = "\x1b[0 q"
	Clear    = "\x1b[2J"
	AltOn    = "\x1b[?1049h"
	AltOff   = "\x1b[?1049l"
	// Bracketed paste: the terminal wraps a paste in 200~ and 201~.
	PasteOn  = "\x1b[?2004h"
	PasteOff = "\x1b[?2004l"
	// Focus reporting: CSI I on gaining focus, CSI O on losing it.
	FocusOn  = "\x1b[?1004h"
	FocusOff = "\x1b[?1004l"
	// Mouse reporting in SGR's form: a press, a move with a button
	// held, and a release (KMouse, KMouseUp).
	MouseOn  = "\x1b[?1000h\x1b[?1002h\x1b[?1006h"
	MouseOff = "\x1b[?1006l\x1b[?1002l\x1b[?1000l"
	// The cursor keys and keypad in application mode, as terminfo's
	// smkx asks. On, st sends home, end and delete as xterm does,
	// modifiers included; off, it sends some as its own sequences.
	KeysOn  = "\x1b[?1h\x1b="
	KeysOff = "\x1b[?1l\x1b>"
	MoveL   = "\x1b[D"
	Sgr0    = "\x1b[0m"
)
