// Key is a key pressed: one with a name, by tty's or F1 to F12, or else what
// it types. As in tty, a paste and the focus are keys too: PASTE, FOCUS and
// BLUR.
type Key struct {
	Held
	Name string // UP, ENTER, F11
	Text string // é, a paste's, or the letter ctrl or alt is held with

	Time time.Duration // as a Mouse has it, and 0 for one no hand pressed
}
