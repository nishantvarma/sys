// Close puts the terminal back as Open found it.
func (t *Term) Close() {
	t.give()
	t.Write(AltOff)
	t.Flush()
	term.Restore(t.fd, t.state)
}
