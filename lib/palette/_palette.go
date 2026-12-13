// Package palette is the colours sys draws with: each role's colour and
// the terminal's 16, painted by name (palette.Accent) through tty.Paint.
// Views give each kind a role, and the palette each role a colour
// (`doc/design/view:/Kinds, never looks/`). The palette is dark, or the one
// SYS_PALETTE names, read once as a program starts, as TERM is: studio
// -w -l starts the window light, and its programs with it.
package palette

import "os"

<<others>>
