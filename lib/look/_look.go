// Package look is how sys looks, in one place: each role's colour and the
// terminal's 16, painted by name (look.Accent) through tty.Paint, and the role
// and the mark of each kind (Of). A view draws by it, and what it draws never
// says how it looks (`doc/design/view.md:/Kinds, never looks/`). The palette
// is dark, or the one SYS_LOOK names, read once as a program starts, as TERM
// is: fr -w -l starts the window light, and its programs with it.
package look

import "os"

<<others>>
