// Mouse asks the terminal to report the mouse, so KMouse and KMouseUp
// arrive as keys. Like focus, Suspend lends it to a child and Resume
// takes it back; a program turns it off at its end with MouseOff.
func (t *Term) Mouse() {
	t.mouse = true
	t.Write(MouseOn)
	t.Flush()
}
