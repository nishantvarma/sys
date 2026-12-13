// take has the screen for the program: the alt screen, blank, no cursor on it,
// and the modes on.
func (t *Term) take() {
	t.Write(AltOn + Civis + Clear)
	for _, m := range t.modes {
		t.Write(m.on)
	}
	t.Flush()
}
