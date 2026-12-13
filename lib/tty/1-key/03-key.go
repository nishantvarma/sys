// Key is one decoded keystroke: a named special key, or a rune. A KPaste
// carries the pasted block in Text. A chord with Ctrl is named C- and
// its letter: C-r. A mouse key has its cell, counted from 1, and its
// Button as the terminal reports it.
type Key struct {
	Name         string
	Rune         rune
	Text         string
	X, Y, Button int
}
