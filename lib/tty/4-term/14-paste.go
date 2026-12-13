// Paste asks the terminal to fence a paste, so it arrives as one key, KPaste,
// and never as the keys its letters name. Like the mouse, Suspend lends it out
// and Resume takes it back; a program turns it off at its end with PasteOff.
func (t *Term) Paste() {
	t.paste = true
	t.Write(PasteOn)
	t.Flush()
}
