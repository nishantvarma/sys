// These are the escape codes a view paints with.
const (
	// terminfo's clear, el, civis and cnorm.
	Clear  = "\x1b[H\x1b[2J"
	ClrEol = "\x1b[K"
	Civis  = "\x1b[?25l"
	Cnorm  = "\x1b[?25h"
	// DECSCUSR cursor shapes, which Shape puts back.
	CurBlock = "\x1b[2 q"
	CurBeam  = "\x1b[6 q"
	AltOn    = "\x1b[?1049h"
	AltOff   = "\x1b[?1049l"
	Sgr0     = "\x1b[0m"
)
