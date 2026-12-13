// Close puts the terminal back as New found it.
func (t *Term) Close() { term.Restore(t.fd, t.state) }
